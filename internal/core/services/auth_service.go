// File: j-ticketing/internal/core/services/auth_service.go
package service

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	dto "j-ticketing/internal/core/dto/auth"
	coremodels "j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/email"
	jwt "j-ticketing/pkg/jwt"
	util "j-ticketing/pkg/utils"
	"log"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// AuthService is the interface for authentication operations
type AuthService interface {
	// Authentication
	LoginAdmin(username, password string) (*dto.TokenResponse, error)
	LoginCustomer(email, password string) (*dto.TokenResponse, error)

	// Token management
	ValidateToken(token string) (bool, error)
	RefreshToken(refreshToken string) (*dto.TokenResponse, error)
	SaveToken(userID, userType, accessToken, refreshToken, ipAddress, userAgent string) error
	RevokeToken(userID, refreshToken string) error

	// Customer management
	CreateCustomer(req *dto.CreateCustomerRequest) (*coremodels.Customer, error)
	ResetCustomerPassword(email string) (*coremodels.Customer, *dto.PasswordChangeResult, error)
	ResetAdminPassword(email string) (*coremodels.Admin, *dto.PasswordChangeResult, error)
}

type authService struct {
	jwtService      jwt.JWTService
	adminRepo       repositories.AdminRepository
	customerRepo    repositories.CustomerRepository
	tokenRepo       repositories.TokenRepository
	emailService    email.EmailService
	accessTokenTTL  int64
	refreshTokenTTL int64
	authAPIBaseURL  string
	httpClient      *http.Client
}

func NewAuthService(
	jwtService jwt.JWTService,
	adminRepo repositories.AdminRepository,
	customerRepo repositories.CustomerRepository,
	tokenRepo repositories.TokenRepository,
	emailService email.EmailService,
	accessTokenTTL, refreshTokenTTL int64,
	authAPIBaseURL string,
) AuthService {
	return &authService{
		jwtService:      jwtService,
		adminRepo:       adminRepo,
		customerRepo:    customerRepo,
		tokenRepo:       tokenRepo,
		emailService:    emailService,
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
		authAPIBaseURL:  authAPIBaseURL,
		httpClient:      &http.Client{Timeout: 10 * time.Second},
	}
}

// ── Zitadel login API types ───────────────────────────────────────────────────

type zitadelLoginRequest struct {
	LoginName string `json:"loginName"`
	Password  string `json:"password"`
}

type zitadelLoginUser struct {
	Email      string `json:"email"`
	FamilyName string `json:"family_name"`
	GivenName  string `json:"given_name"`
	Name       string `json:"name"`
	OrgID      string `json:"orgId"`
	OrgName    string `json:"orgName"`
	Sub        string `json:"sub"` // Zitadel user ID
}

type zitadelLoginResponse struct {
	OrgID     string           `json:"orgId"`
	OrgName   string           `json:"orgName"`
	SessionID string           `json:"sessionId"`
	Success   bool             `json:"success"`
	User      zitadelLoginUser `json:"user"`
	UserID    string           `json:"userId"`
}

// ── callLoginAPI calls POST /api/auth/login and returns the Zitadel user ID ──

func (s *authService) callLoginAPI(loginName, password string) (*zitadelLoginResponse, error) {
	body, err := json.Marshal(zitadelLoginRequest{
		LoginName: loginName,
		Password:  password,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, s.authAPIBaseURL+"/api/auth/login", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("request build error: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, errors.New("invalid credentials")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth api returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result zitadelLoginResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal error: %w", err)
	}

	if !result.Success || result.UserID == "" {
		return nil, errors.New("invalid credentials")
	}

	return &result, nil
}

// ── LoginAdmin ────────────────────────────────────────────────────────────────

func (s *authService) LoginAdmin(username, password string) (*dto.TokenResponse, error) {
	// Verify credentials via Zitadel login API
	loginResp, err := s.callLoginAPI(username, password)
	if err != nil {
		return nil, err
	}

	// Match returned Zitadel user ID to local admin record
	admin, err := s.adminRepo.FindByZitadelID(loginResp.UserID)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if admin.IsDisabled {
		return nil, errors.New("account is disabled")
	}

	userClaims := &dto.UserClaims{
		UserID:   strconv.FormatUint(uint64(admin.AdminId), 10),
		Username: admin.Username,
		FullName: admin.FullName,
		UserType: "admin",
		Role:     admin.Role,
		Roles:    []string{admin.Role},
	}

	accessToken, err := s.jwtService.GenerateToken(userClaims, false)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.jwtService.GenerateToken(userClaims, true)
	if err != nil {
		return nil, err
	}

	userInfo := dto.UserInfo{
		AdminID:    admin.AdminId,
		Username:   admin.Username,
		Role:       admin.Role,
		FullName:   admin.FullName,
		Email:      admin.Email,
		ContactNo:  admin.ContactNo,
		IsDisabled: admin.IsDisabled,
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    s.accessTokenTTL,
		User:         userInfo,
	}, nil
}

// ── LoginCustomer ─────────────────────────────────────────────────────────────

func (s *authService) LoginCustomer(email, password string) (*dto.TokenResponse, error) {
	// Verify credentials via Zitadel login API (customers use email as loginName)
	loginResp, err := s.callLoginAPI(email, password)
	if err != nil {
		return nil, err
	}

	// Match returned Zitadel user ID to local customer record
	customer, err := s.customerRepo.FindByZitadelID(loginResp.UserID)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if customer.IsDisabled {
		return nil, errors.New("account is disabled")
	}

	userClaims := &dto.UserClaims{
		UserID:   customer.CustId,
		Username: customer.Email,
		FullName: customer.FullName,
		UserType: "customer",
		Role:     "CUSTOMER",
		Roles:    []string{"CUSTOMER"},
	}

	accessToken, err := s.jwtService.GenerateToken(userClaims, false)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.jwtService.GenerateToken(userClaims, true)
	if err != nil {
		return nil, err
	}

	userInfo := dto.UserInfo{
		CustID:           customer.CustId,
		Email:            customer.Email,
		IdentificationNo: customer.IdentificationNo,
		IsDisabled:       customer.IsDisabled,
		ContactNo:        customer.ContactNo.String,
		Role:             "CUSTOMER",
		FullName:         customer.FullName,
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    s.accessTokenTTL,
		User:         userInfo,
	}, nil
}

// ── Everything below is unchanged ─────────────────────────────────────────────

func (s *authService) ValidateToken(token string) (bool, error) {
	claims, err := s.jwtService.ValidateToken(token)
	if err != nil {
		return false, err
	}

	lookupID := claims.Username

	_, err = s.tokenRepo.FindByUserIdAndAccessToken(lookupID, token)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (s *authService) RefreshToken(refreshToken string) (*dto.TokenResponse, error) {
	claims, err := s.jwtService.ValidateToken(refreshToken)
	if err != nil {
		fmt.Printf("Refresh token failed JWT validation: %v\n", err)
		return nil, err
	}

	lookupID := claims.Username
	fmt.Printf("Refreshing token for user: %s\n", lookupID)

	dbToken, err := s.tokenRepo.FindByUserIdAndRefreshToken(lookupID, refreshToken)
	if err != nil {
		fmt.Printf("Refresh token not found in database for user %s: %v\n", lookupID, err)
		return nil, errors.New("invalid refresh token")
	}

	accessToken, err := s.jwtService.GenerateToken(claims, false)
	if err != nil {
		fmt.Printf("Error generating new access token: %v\n", err)
		return nil, err
	}

	dbToken.AccessToken = accessToken
	dbToken.UpdatedAt = time.Now()
	if err := s.tokenRepo.UpdateToken(dbToken); err != nil {
		fmt.Printf("Warning: Failed to update token in database: %v\n", err)
	} else {
		fmt.Printf("Successfully updated access token for user %s\n", lookupID)
	}

	if claims.UserType == "admin" {
		admin, err := s.adminRepo.FindByUsername(claims.Username)
		if err != nil {
			return nil, errors.New("invalid credentials -> name")
		}

		userInfo := dto.UserInfo{
			AdminID:  admin.AdminId,
			Username: admin.Username,
			Role:     admin.Role,
			FullName: admin.FullName,
		}

		return &dto.TokenResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    s.accessTokenTTL,
			User:         userInfo,
		}, nil
	} else {
		customer, err := s.customerRepo.FindByEmail(claims.Username)
		if err != nil {
			return nil, errors.New("invalid credentials")
		}

		if customer.IsDisabled {
			return nil, errors.New("account is disabled")
		}

		userInfo := dto.UserInfo{
			CustID:           customer.CustId,
			Email:            customer.Email,
			IdentificationNo: customer.IdentificationNo,
			IsDisabled:       customer.IsDisabled,
			ContactNo:        customer.ContactNo.String,
			Role:             claims.UserType,
			FullName:         customer.FullName,
		}

		return &dto.TokenResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    s.accessTokenTTL,
			User:         userInfo,
		}, nil
	}
}

func (s *authService) SaveToken(userID, userType, accessToken, refreshToken, ipAddress, userAgent string) error {
	count, err := s.tokenRepo.CountByUserId(userID)
	if err != nil {
		fmt.Printf("Error counting tokens for user %s: %v\n", userID, err)
	}

	fmt.Printf("User %s has %d existing tokens\n", userID, count)

	if count >= 3 {
		oldestToken, err := s.tokenRepo.FindOldestByUserId(userID)
		if err != nil {
			fmt.Printf("Error finding oldest token for user %s: %v\n", userID, err)
		} else {
			if err := s.tokenRepo.DeleteToken(oldestToken); err != nil {
				fmt.Printf("Error deleting oldest token for user %s: %v\n", userID, err)
			} else {
				fmt.Printf("Successfully deleted oldest token (ID: %d) for user %s\n", oldestToken.TokenId, userID)
			}
		}
	}

	token := &coremodels.Token{
		UserId:       userID,
		UserType:     userType,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IpAddress:    sql.NullString{String: ipAddress, Valid: ipAddress != ""},
		UserAgent:    sql.NullString{String: userAgent, Valid: userAgent != ""},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err = s.tokenRepo.Create(token)
	if err != nil {
		fmt.Printf("Error creating token for user %s: %v\n", userID, err)
		return err
	}

	fmt.Printf("Token created successfully for user %s\n", userID)
	return nil
}

func (s *authService) RevokeToken(userID, accessToken string) error {
	return s.tokenRepo.DeleteByUserIdAndAccessToken(userID, accessToken)
}

func (s *authService) CreateCustomer(req *dto.CreateCustomerRequest) (*coremodels.Customer, error) {
	existingCustomer, err := s.customerRepo.FindByEmail(req.Email)
	if err == nil && existingCustomer != nil {
		return nil, errors.New("email already exists")
	}

	custID, err := util.GenerateCustomerID("CUST")
	if err != nil {
		return nil, fmt.Errorf("failed to generate customer ID: %w", err)
	}

	var hashedPassword sql.NullString
	if req.Password != "" {
		pwHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		hashedPassword = sql.NullString{String: string(pwHash), Valid: true}
	}

	customer := &coremodels.Customer{
		CustId:           custID,
		Email:            req.Email,
		Password:         hashedPassword,
		IdentificationNo: req.IdentificationNo,
		FullName:         req.FullName,
		ContactNo:        sql.NullString{String: req.ContactNo, Valid: req.ContactNo != ""},
		IsDisabled:       false,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.customerRepo.Create(customer); err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}

	customer.Password = sql.NullString{String: "", Valid: false}

	return customer, nil
}

func (s *authService) ResetCustomerPassword(email string) (*coremodels.Customer, *dto.PasswordChangeResult, error) {
	customer, err := s.customerRepo.FindByEmail(email)

	if err != nil {
		return customer,
			&dto.PasswordChangeResult{
				Success: true,
				Message: "If your email exists in our system, you will receive a password reset email shortly.",
			}, nil
	}

	newPassword, err := util.GenerateRandomPassword(12)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate password: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to hash password: %w", err)
	}

	customer.Password = sql.NullString{String: string(hashedPassword), Valid: true}
	customer.UpdatedAt = time.Now()

	if err := s.customerRepo.Update(customer); err != nil {
		return nil, nil, fmt.Errorf("failed to update customer password: %w", err)
	}

	err = s.emailService.SendPasswordResetEmail(email, newPassword)
	if err != nil {
		log.Printf("Failed to send password reset email to %s: %v", email, err)
	}

	return customer,
		&dto.PasswordChangeResult{
			Success: true,
			Message: "If your email exists in our system, you will receive a password reset email shortly.",
		}, nil
}

func (s *authService) ResetAdminPassword(email string) (*coremodels.Admin, *dto.PasswordChangeResult, error) {
	admin, err := s.adminRepo.FindByEmail(email)

	if err != nil {
		return admin,
			&dto.PasswordChangeResult{
				Success: true,
				Message: "If your email exists in our system, you will receive a password reset email shortly.",
			}, nil
	}

	newPassword, err := util.GenerateRandomPassword(12)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate password: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to hash password: %w", err)
	}

	admin.Password = string(hashedPassword)
	admin.UpdatedAt = time.Now()

	if err := s.adminRepo.Update(admin); err != nil {
		return nil, nil, fmt.Errorf("failed to update admin password: %w", err)
	}

	err = s.emailService.SendPasswordResetEmail(email, newPassword)
	if err != nil {
		log.Printf("Failed to send password reset email to %s: %v", email, err)
	}

	return admin,
		&dto.PasswordChangeResult{
			Success: true,
			Message: "If your email exists in our system, you will receive a password reset email shortly.",
		}, nil
}

// keep strconv referenced to avoid import error if used elsewhere in build
var _ = strconv.Itoa
