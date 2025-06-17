// File: j-ticketing/internal/core/services/admin_service.go
package service

import (
	"fmt"
	dto "j-ticketing/internal/core/dto/admin"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/utils"
	"strconv"
	"time"
)

type AdminServiceExtended struct {
	adminRepo repositories.AdminRepository
	tokenRepo repositories.TokenRepository
}

func NewAdminServiceExtended(adminRepo repositories.AdminRepository, tokenRepo repositories.TokenRepository) *AdminServiceExtended {
	return &AdminServiceExtended{
		adminRepo: adminRepo,
		tokenRepo: tokenRepo,
	}
}

func (s *AdminServiceExtended) GetAdminByID(id string) (*models.Admin, error) {
	adminID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid admin ID format")
	}
	return s.adminRepo.FindByID(uint(adminID))
}

func (s *AdminServiceExtended) UpdateAdminProfile(adminID string, req dto.UpdateAdminProfileRequest) (*models.Admin, error) {
	// Convert string ID to uint
	adminIDUint, err := strconv.ParseUint(adminID, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid admin ID format")
	}

	admin, err := s.adminRepo.FindByID(uint(adminIDUint))
	if err != nil {
		return nil, fmt.Errorf("admin not found")
	}

	admin.FullName = req.FullName
	admin.Email = req.Email
	admin.ContactNo = req.ContactNo
	admin.UpdatedAt = time.Now()

	err = s.adminRepo.Update(admin)
	if err != nil {
		return nil, err
	}

	return admin, nil
}

func (s *AdminServiceExtended) ChangePassword(adminID string, req dto.ChangePasswordRequest) (*models.Admin, error) {
	// Convert string ID to uint
	adminIDUint, err := strconv.ParseUint(adminID, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid admin ID format")
	}

	admin, err := s.adminRepo.FindByID(uint(adminIDUint))
	if err != nil {
		return nil, fmt.Errorf("admin not found")
	}

	err = utils.CheckPassword(req.CurrentPassword, admin.Password)
	if err != nil {
		return nil, fmt.Errorf("current password is incorrect")
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}

	admin.Password = hashedPassword
	admin.UpdatedAt = time.Now()

	err = s.adminRepo.Update(admin)
	if err != nil {
		return nil, err
	}

	return admin, nil
}

// Admin Management Methods (for SYSADMIN managing other admins)

func (s *AdminServiceExtended) GetAllAdmins() (*dto.AllAdminResponse, error) {
	admins, err := s.adminRepo.List()
	if err != nil {
		return nil, err
	}

	var adminDTOs []dto.AdminManagement
	for _, admin := range admins {
		adminDTOs = append(adminDTOs, dto.AdminManagement{
			AdminID:    int(admin.AdminId),
			Username:   admin.Username,
			FullName:   admin.FullName,
			Email:      admin.Email,
			ContactNo:  admin.ContactNo,
			Role:       admin.Role,
			IsDisabled: admin.IsDisabled,
		})
	}

	return &dto.AllAdminResponse{
		Admins: adminDTOs,
	}, nil
}

func (s *AdminServiceExtended) CreateAdmin(req dto.CreateAdminRequest) (*models.Admin, error) {
	existingAdmin, err := s.adminRepo.FindByUsername(req.Username)
	if err == nil && existingAdmin != nil {
		return nil, fmt.Errorf("username already exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	admin := &models.Admin{
		Username:   req.Username,
		Password:   hashedPassword,
		FullName:   req.FullName,
		Email:      req.Email,
		ContactNo:  req.ContactNo,
		Role:       req.Role,
		IsDisabled: req.IsDisabled,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	err = s.adminRepo.Create(admin)
	if err != nil {
		return nil, err
	}

	return admin, nil
}

func (s *AdminServiceExtended) UpdateAdminManagement(req dto.UpdateAdminManagementRequest) (*models.Admin, error) {
	admin, err := s.adminRepo.FindByID(req.AdminID)
	if err != nil {
		return nil, fmt.Errorf("admin not found")
	}

	// Check if admin is being disabled
	wasEnabled := !admin.IsDisabled
	willBeDisabled := req.IsDisabled

	admin.FullName = req.FullName
	admin.Email = req.Email
	admin.ContactNo = req.ContactNo
	admin.Role = req.Role
	admin.IsDisabled = req.IsDisabled
	admin.UpdatedAt = time.Now()

	err = s.adminRepo.Update(admin)
	if err != nil {
		return nil, err
	}

	if wasEnabled && willBeDisabled {
		err = s.removeAdminTokens(admin.Username)
		if err != nil {
			fmt.Printf("Warning: Failed to remove tokens for disabled admin %s: %v\n", admin.Username, err)
		}
	}

	return admin, nil
}

func (s *AdminServiceExtended) DeleteAdmin(req dto.DeleteAdminRequest) error {
	admin, err := s.adminRepo.FindByID(req.AdminID)
	if err != nil {
		return fmt.Errorf("admin not found")
	}

	err = s.removeAdminTokens(admin.Username)
	if err != nil {
		// Log error but continue with deletion
		fmt.Printf("Warning: Failed to remove tokens for admin %s: %v\n", admin.Username, err)
	}

	return s.adminRepo.Delete(req.AdminID)
}

func (s *AdminServiceExtended) removeAdminTokens(username string) error {

	fmt.Printf("Removing all tokens for admin: %s\n", username)
	return nil // Placeholder - implement actual token removal
}
