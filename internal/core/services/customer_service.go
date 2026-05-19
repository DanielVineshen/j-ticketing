// File: j-ticketing/internal/core/services/customer_service.go
package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	customerDto "j-ticketing/internal/core/dto/customer"
	dto "j-ticketing/internal/core/dto/customer"
	orderDto "j-ticketing/internal/core/dto/order"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/cache"
	"j-ticketing/pkg/utils"
	"time"

	"github.com/redis/go-redis/v9"
)

// CustomerService handles customer-related operations
//type CustomerService interface {
//	GetAllCustomers() (customerDto.DetailedCustomerResponse, error)
//	RegisterCustomer(email, password, identificationNo, fullName, contactNo string) (*models.Customer, error)
//	GetCustomerByID(id string) (*models.Customer, error)
//	UpdateCustomer(id string, req dto.UpdateCustomerRequest) (*models.Customer, error)
//	ChangePassword(id, currentPassword, newPassword string) (*models.Customer, error)
//	ListCustomers() ([]models.Customer, error)
//	GetCustomerByEmail(email string) (*models.Customer, error)
//	CreateCustomerLog(logType string, title string, message string, customer models.Customer) error
//}

type CustomerService struct {
	customerRepo    repositories.CustomerRepository
	customerLogRepo *repositories.CustomerLogRepository
	cache           *cache.RedisClient
}

// NewCustomerService creates a new customer service
func NewCustomerService(customerRepo repositories.CustomerRepository, customerLogRepo *repositories.CustomerLogRepository, cache *cache.RedisClient) *CustomerService {
	return &CustomerService{
		customerRepo:    customerRepo,
		customerLogRepo: customerLogRepo,
		cache:           cache,
	}
}

const customerManagementCacheTTL = 30 * time.Second
const customerManagementCachePrefix = "customers:management:"

func (s *CustomerService) GetCustomersPaginated(page, limit int, query string) (customerDto.PaginatedCustomerResponse, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("%spage:%d:limit:%d:query:%s", customerManagementCachePrefix, page, limit, query)

	// Try cache first
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
			var response customerDto.PaginatedCustomerResponse
			if err := json.Unmarshal([]byte(cached), &response); err == nil {
				return response, nil
			}
		} else if err != redis.Nil {
			// Log unexpected Redis errors but don't fail the request
			fmt.Printf("Redis GET error for key %s: %v\n", cacheKey, err)
		}
	}

	// Cache miss — query DB
	offset := (page - 1) * limit

	totalCount, err := s.customerRepo.Count(query)
	if err != nil {
		return customerDto.PaginatedCustomerResponse{}, err
	}

	customers, err := s.customerRepo.FindPaginated(offset, limit, query)
	if err != nil {
		return customerDto.PaginatedCustomerResponse{}, err
	}

	detailedCustomers := make([]customerDto.DetailedCustomer, 0, len(customers))
	for _, customer := range customers {
		dto, err := s.mapCustomerToDTO(&customer)
		if err != nil {
			return customerDto.PaginatedCustomerResponse{}, err
		}
		detailedCustomers = append(detailedCustomers, dto)
	}

	hasNext := int64(offset+limit) < totalCount

	response := customerDto.PaginatedCustomerResponse{
		Customers:  detailedCustomers,
		TotalCount: totalCount,
		HasNext:    hasNext,
		Page:       page,
		Limit:      limit,
	}

	// Store in cache
	if s.cache != nil {
		if data, err := json.Marshal(response); err == nil {
			if err := s.cache.Set(ctx, cacheKey, string(data), customerManagementCacheTTL); err != nil {
				fmt.Printf("Redis SET error for key %s: %v\n", cacheKey, err)
			}
		}
	}

	return response, nil
}

func (s *CustomerService) GetAllCustomers() (customerDto.DetailedCustomerResponse, error) {
	customers, err := s.customerRepo.FindAll()
	if err != nil {
		return customerDto.DetailedCustomerResponse{}, err
	}

	response := customerDto.DetailedCustomerResponse{
		DetailedCustomers: make([]customerDto.DetailedCustomer, 0, len(customers)),
	}

	for _, customer := range customers {
		customerDTO, err := s.mapCustomerToDTO(&customer)
		if err != nil {
			return customerDto.DetailedCustomerResponse{}, err
		}

		response.DetailedCustomers = append(response.DetailedCustomers, customerDTO)
	}

	return response, nil
}

func (s *CustomerService) mapCustomerToDTO(customer *models.Customer) (customerDto.DetailedCustomer, error) {
	cust := customerDto.DetailedCustomer{
		CustID:            customer.CustId,
		Email:             customer.Email,
		FullName:          customer.FullName,
		IdentificationNo:  customer.IdentificationNo,
		IsDisabled:        customer.IsDisabled,
		ContactNo:         getStringFromNullString(customer.ContactNo),
		OrderTicketGroups: make([]orderDto.OrderProfileDTO, 0),
		CustomerLogs:      make([]customerDto.CustomerLog, 0),
	}

	customerLogs := customer.CustomerLogs

	for _, log := range customerLogs {
		customerLog := customerDto.CustomerLog{
			CustLogId: log.CustLogId,
			CustId:    log.CustId,
			Type:      log.Type,
			Title:     log.Title,
			Message:   log.Message,
			Date:      log.Date,
			CreatedAt: log.CreatedAt.Format(time.RFC3339),
			UpdatedAt: log.UpdatedAt.Format(time.RFC3339),
		}

		cust.CustomerLogs = append(cust.CustomerLogs, customerLog)
	}

	orderTicketGroups := customer.OrderTicketGroups

	for _, order := range orderTicketGroups {
		orderProfile := orderDto.OrderProfileDTO{
			OrderTicketGroupId: order.OrderTicketGroupId,
			TicketGroupId:      order.TicketGroupId,
			CustId:             order.CustId,
			TransactionId:      order.TransactionId,
			OrderNo:            order.OrderNo,
			TransactionStatus:  order.TransactionStatus,
			TransactionDate:    order.TransactionDate,
			MsgToken:           order.MsgToken,
			BillId:             order.BillId,
			ProductId:          order.ProductId,
			TotalAmount:        order.TotalAmount,
			BuyerName:          order.BuyerName,
			BuyerEmail:         order.BuyerEmail,
			ProductDesc:        order.ProductDesc,
			OrderTicketInfo:    make([]orderDto.OrderTicketInfoDTO, 0),
			OrderTicketLog:     make([]orderDto.OrderTicketLogDTO, 0),
			CreatedAt:          order.CreatedAt.Format(time.RFC3339),
			UpdatedAt:          order.UpdatedAt.Format(time.RFC3339),
		}

		// Use preloaded OrderTicketInfos directly (no database call)
		for _, info := range order.OrderTicketInfos {
			infoDTO := orderDto.OrderTicketInfoDTO{
				OrderTicketInfoId:  info.OrderTicketInfoId,
				OrderTicketGroupId: info.OrderTicketGroupId,
				ItemId:             info.ItemId,
				UnitPrice:          info.UnitPrice,
				ItemDesc1:          info.ItemDesc1,
				ItemDesc2:          info.ItemDesc2,
				ItemDesc3:          info.ItemDesc3,
				PrintType:          info.PrintType,
				QuantityBought:     info.QuantityBought,
				EncryptedId:        info.EncryptedId,
				AdmitDate:          info.AdmitDate,
				Variant:            info.Variant,
				CreatedAt:          info.CreatedAt.Format(time.RFC3339),
				UpdatedAt:          info.UpdatedAt.Format(time.RFC3339),
			}

			if info.Twbid.Valid {
				infoDTO.Twbid = info.Twbid.String
			}

			orderProfile.OrderTicketInfo = append(orderProfile.OrderTicketInfo, infoDTO)
		}

		for _, ticket := range order.OrderTicketLogs {
			ticketDTO := orderDto.OrderTicketLogDTO{
				OrderTicketLogId:   ticket.OrderTicketLogId,
				OrderTicketGroupId: ticket.OrderTicketGroupId,
				PerformedBy:        getStringFromNullString(ticket.PerformedBy),
				Type:               ticket.Type,
				Title:              ticket.Title,
				Message:            ticket.Message,
				Date:               ticket.Date,
				CreatedAt:          ticket.CreatedAt.Format(time.RFC3339),
				UpdatedAt:          ticket.UpdatedAt.Format(time.RFC3339),
			}

			orderProfile.OrderTicketLog = append(orderProfile.OrderTicketLog, ticketDTO)
		}

		cust.OrderTicketGroups = append(cust.OrderTicketGroups, orderProfile)
	}

	return cust, nil
}

func (s *CustomerService) GetCustomerByEmail(email string) (*models.Customer, error) {
	// This simply calls the repository's FindByEmail method
	return s.customerRepo.FindByEmail(email)
}

// RegisterCustomer registers a new customer
func (s *CustomerService) RegisterCustomer(email, password, identificationNo, fullName, contactNo string) (*models.Customer, error) {
	// Check if email already exists
	existingCustomer, err := s.customerRepo.FindByEmail(email)
	if err == nil && existingCustomer != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Initialize password as a null string
	var passwordField sql.NullString

	// Only hash and set password if it's provided
	if password != "" {
		// Hash the password
		hashedPassword, err := utils.HashPassword(password)
		if err != nil {
			return nil, err
		}

		// Set the password field with the hashed password
		passwordField = sql.NullString{
			String: hashedPassword,
			Valid:  true,
		}
	} else {
		// If no password is provided, leave it as NULL in the database
		passwordField = sql.NullString{
			String: "",
			Valid:  false,
		}
	}

	// Generate a unique customer ID
	custID, err := utils.GenerateRandomToken(8)
	if err != nil {
		return nil, err
	}
	custID = fmt.Sprintf("CUST-%s", custID[:8])

	// Create the customer
	customer := &models.Customer{
		CustId:           custID,
		Email:            email,
		Password:         passwordField,
		IdentificationNo: identificationNo,
		FullName:         fullName,
		ContactNo:        sql.NullString{String: contactNo, Valid: contactNo != ""},
		IsDisabled:       false,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Save to database
	err = s.customerRepo.Create(customer)
	if err != nil {
		return nil, err
	}

	// Invalidate management cache since total count and pages changed
	if s.cache != nil {
		ctx := context.Background()
		if err := s.cache.DeleteByPattern(ctx, customerManagementCachePrefix+"*"); err != nil {
			fmt.Printf("Redis invalidation error on RegisterCustomer: %v\n", err)
		}
	}

	return customer, nil
}

// GetCustomerByID retrieves a customer by ID
func (s *CustomerService) GetCustomerByID(id string) (*models.Customer, error) {
	return s.customerRepo.FindByID(id)
}

// UpdateCustomer updates a customer's information
func (s *CustomerService) UpdateCustomer(id string, req dto.UpdateCustomerRequest) (*models.Customer, error) {
	customer, err := s.customerRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	customer.Email = req.Email
	customer.FullName = req.FullName
	customer.IdentificationNo = req.IdentificationNo

	// Handle contact number (can be null)
	customer.ContactNo = sql.NullString{
		String: req.ContactNo,
		Valid:  req.ContactNo != "",
	}

	customer.UpdatedAt = time.Now()

	err = s.customerRepo.Update(customer)
	if err != nil {
		return nil, err
	}

	// Invalidate management cache pages since this customer's data changed
	if s.cache != nil {
		ctx := context.Background()
		if err := s.cache.DeleteByPattern(ctx, customerManagementCachePrefix+"*"); err != nil {
			fmt.Printf("Redis invalidation error on UpdateCustomer: %v\n", err)
		}
	}

	return customer, nil
}

// ChangePassword changes a customer's password
func (s *CustomerService) ChangePassword(id, currentPassword, newPassword string) (*models.Customer, error) {
	customer, err := s.customerRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Verify current password
	err = utils.CheckPassword(currentPassword, customer.Password.String)
	if err != nil {
		return nil, fmt.Errorf("current password is incorrect")
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return nil, err
	}

	customer.Password = sql.NullString{
		String: hashedPassword,
		Valid:  hashedPassword != "", // Will be NULL if contactNo is empty
	}

	customer.UpdatedAt = time.Now()

	return customer, s.customerRepo.Update(customer)
}

// ListCustomers lists all customers
func (s *CustomerService) ListCustomers() ([]models.Customer, error) {
	customers, err := s.customerRepo.List()
	if err != nil {
		return nil, err
	}

	// Remove password from response
	for i := range customers {
		customers[i].Password = sql.NullString{
			String: "",
			Valid:  false,
		}
	}

	return customers, nil
}

func (s *CustomerService) CreateCustomerLog(logType string, title string, message string, customer models.Customer) error {
	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}

	customerLog := models.CustomerLog{
		CustId:  customer.CustId,
		Type:    logType,
		Title:   title,
		Message: message,
		Date:    malaysiaTime,
	}

	err = s.customerLogRepo.Create(&customerLog)
	if err != nil {
		return err
	}

	return nil
}

func getStringFromNullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return "" // Return empty string if NULL
}

func nullStringToPointer(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}

// CustomerDateRangeResponse represents the JSON response structure
type CustomerDateRangeResponse struct {
	StartDate    string              `json:"startDate"`
	EndDate      string              `json:"endDate"`
	TotalRecords int                 `json:"totalRecords"`
	DailyData    []CustomerDailyData `json:"dailyData"`
}

type CustomerDailyData struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// GetCustomerRecordsByDateRange retrieves customer records grouped by day within date range
func (s *CustomerService) GetCustomerRecordsByDateRange(startDate, endDate string) (*CustomerDateRangeResponse, error) {
	// Fetch all customers within the date range using repository
	customers, err := s.customerRepo.FindByDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch customers: %v", err)
	}

	// Group customers by date
	dailyCounts := make(map[string]int)

	for _, customer := range customers {
		// Convert UTC CreatedAt to Malaysia timezone
		malaysiaTime, err := utils.ToMalaysiaTime(customer.CreatedAt)
		if err != nil {
			continue // Skip if timezone conversion fails
		}

		dateStr := malaysiaTime.Format(utils.DateOnlyFormat)
		dailyCounts[dateStr]++
	}

	// Generate complete date range (including days with 0 records)
	dates := s.generateDateRange(startDate, endDate)
	dailyData := make([]CustomerDailyData, 0)
	totalRecords := 0

	for _, date := range dates {
		count := dailyCounts[date] // Will be 0 if date not in map
		dailyData = append(dailyData, CustomerDailyData{
			Date:  date,
			Count: count,
		})
		totalRecords += count
	}

	return &CustomerDateRangeResponse{
		StartDate:    startDate,
		EndDate:      endDate,
		TotalRecords: totalRecords,
		DailyData:    dailyData,
	}, nil
}

// generateDateRange generates a slice of date strings between start and end dates
func (s *CustomerService) generateDateRange(startDate, endDate string) []string {
	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	var dates []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format(utils.DateOnlyFormat))
	}

	return dates
}
