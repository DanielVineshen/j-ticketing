// File: j-ticketing/internal/db/repositories/order_ticket_group_repository.go
package repositories

import (
	"errors"
	"fmt"
	"j-ticketing/internal/db/models"
	"j-ticketing/pkg/utils"
	"time"

	"gorm.io/gorm"
)

// OrderTicketGroupRepository handles database operations for order ticket groups
type OrderTicketGroupRepository struct {
	db *gorm.DB
}

// NewOrderTicketGroupRepository creates a new order ticket group repository
func NewOrderTicketGroupRepository(db *gorm.DB) *OrderTicketGroupRepository {
	return &OrderTicketGroupRepository{db: db}
}

func (r *OrderTicketGroupRepository) FindOrderWithinDateRange(startDate, endDate string) ([]models.OrderTicketGroup, error) {
	startTime, err := time.Parse(utils.DateOnlyFormat, startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format: %v", err)
	}

	endTime, err := time.Parse(utils.DateOnlyFormat, endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format: %v", err)
	}

	// Set end time to end of day
	endTime = endTime.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	var orderTicketGroups []models.OrderTicketGroup
	result := r.db.Where("admit_date >= ? AND admit_date <= ?", startTime, endTime).
		Order("admit_date DESC").
		Find(&orderTicketGroups)
	return orderTicketGroups, result.Error
}

// FindAll returns all order ticket groups
func (r *OrderTicketGroupRepository) FindAllSuccessfulOrders() ([]models.OrderTicketGroup, error) {
	var orderTicketGroups []models.OrderTicketGroup
	result := r.db.
		Where("transaction_status >= 'success'").
		Preload("Customer", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("OrderTicketInfos", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Order("order_ticket_group_id DESC").
		Find(&orderTicketGroups)
	return orderTicketGroups, result.Error
}

// FindAll returns all order ticket groups
func (r *OrderTicketGroupRepository) FindAll() ([]models.OrderTicketGroup, error) {
	var orderTicketGroups []models.OrderTicketGroup
	result := r.db.
		Preload("OrderTicketLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Customer", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("OrderTicketInfos", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.TicketTags.Tag").
		Preload("TicketGroup.GroupGalleries").
		Preload("TicketGroup.TicketDetails").
		Preload("TicketGroup.TicketVariants").
		Order("order_ticket_group_id DESC").
		Find(&orderTicketGroups)
	return orderTicketGroups, result.Error
}

func (r *OrderTicketGroupRepository) FindByDateRange(orderNo string, startDate, endDate string) ([]models.OrderTicketGroup, error) {
	var orders []models.OrderTicketGroup

	// Start with base query
	query := r.db

	// Add orderNo filter if provided
	if orderNo != "" {
		query = query.Where("order_no = ?", orderNo)
	}

	// Add date range filter if both dates provided
	if startDate != "" && endDate != "" {
		startDateTime := startDate + " 00:00:00"
		endDateTime := endDate + " 23:59:59"

		// Default to original string values
		startUTC := startDateTime
		endUTC := endDateTime

		// Try to parse and subtract 8 hours, fallback to original if error
		if start, err := time.Parse("2006-01-02 15:04:05", startDateTime); err == nil {
			startUTC = start.Add(-8 * time.Hour).Format("2006-01-02 15:04:05")
		}

		if end, err := time.Parse("2006-01-02 15:04:05", endDateTime); err == nil {
			endUTC = end.Add(-8 * time.Hour).Format("2006-01-02 15:04:05")
		}

		query = query.Where("(transaction_date >= ? AND transaction_date <= ?) OR (transaction_date = '' AND created_at >= ? AND created_at <= ?)", startDateTime, endDateTime, startUTC, endUTC)
	}

	// Execute query with preloads
	result := query.
		Preload("OrderTicketLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Customer", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("OrderTicketInfos", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.TicketTags").
		Preload("TicketGroup.TicketTags.Tag").
		Preload("TicketGroup.GroupGalleries").
		Preload("TicketGroup.TicketDetails").
		Preload("TicketGroup.TicketVariants").
		Order("order_ticket_group_id DESC").
		Find(&orders)

	return orders, result.Error
}

// FindByID finds an order ticket group by ID
func (r *OrderTicketGroupRepository) FindByID(id uint) (*models.OrderTicketGroup, error) {
	var orderTicketGroup models.OrderTicketGroup
	result := r.db.First(&orderTicketGroup, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &orderTicketGroup, nil
}

// FindByCustomerID finds order ticket groups by customer ID
func (r *OrderTicketGroupRepository) FindByCustomerID(custID string) ([]models.OrderTicketGroup, error) {
	var orderTicketGroups []models.OrderTicketGroup
	result := r.db.Where("cust_id = ?", custID).
		Preload("OrderTicketLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.TicketTags", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.TicketTags.Tag", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.GroupGalleries", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.TicketDetails", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("OrderTicketInfos", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup.TicketVariants", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Order("order_ticket_group_id DESC").
		Find(&orderTicketGroups)
	return orderTicketGroups, result.Error
}

// FindWithOrderTicketGroupId finds an order ticket group with all its details
func (r *OrderTicketGroupRepository) FindWithOrderTicketGroupId(id uint) (*models.OrderTicketGroup, error) {
	var orderTicketGroup models.OrderTicketGroup
	result := r.db.
		Preload("OrderTicketLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("OrderTicketInfos", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Customer", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		First(&orderTicketGroup, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &orderTicketGroup, nil
}

// FindWithOrderTicketGroupId finds an order ticket group with all its details
func (r *OrderTicketGroupRepository) FindWithOrderNoAndEmail(orderNo string, email string) (*models.OrderTicketGroup, error) {
	var order models.OrderTicketGroup

	result := r.db.
		Preload("OrderTicketLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("OrderTicketInfos", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("TicketGroup", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Customer", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Where("order_no = ? AND buyer_email = ?", orderNo, email).
		First(&order)
	if result.Error != nil {
		return nil, result.Error
	}
	return &order, nil
}

func (r *OrderTicketGroupRepository) FindEmailPendingOrderTicketGroups() ([]models.OrderTicketGroup, error) {
	var orders []models.OrderTicketGroup

	result := r.db.Where("transaction_status = 'success' AND is_email_sent = 0 AND transaction_date != ''").Find(&orders)
	if result.Error != nil {
		return nil, result.Error
	}
	return orders, nil
}

// FindByOrderNo finds a order ticket group by its order number
func (r *OrderTicketGroupRepository) FindByOrderNo(orderNo string) (*models.OrderTicketGroup, error) {
	var order models.OrderTicketGroup

	result := r.db.Where("order_no = ?", orderNo).Preload("Customer").First(&order)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil // No error, but order not found
		}
		return nil, result.Error
	}

	return &order, nil
}

// Create creates a new order ticket group
func (r *OrderTicketGroupRepository) Create(orderTicketGroup *models.OrderTicketGroup) (*models.OrderTicketGroup, error) {
	result := r.db.Create(orderTicketGroup)
	if result.Error != nil {
		return nil, result.Error
	}

	// GORM automatically populates the ID and timestamps in the original struct
	return orderTicketGroup, nil
}

// Update updates an order ticket group
func (r *OrderTicketGroupRepository) Update(orderTicketGroup *models.OrderTicketGroup) error {
	return r.db.Save(orderTicketGroup).Error
}

func (r *OrderTicketGroupRepository) FindAllInitiateOrders() ([]models.OrderTicketGroup, error) {
	var orderTicketGroups []models.OrderTicketGroup

	// Calculate the time 60 minutes ago from now (in UTC)
	fifteenMinutesAgo := time.Now().UTC().Add(-60 * time.Minute)

	result := r.db.
		Preload("Customer").
		Where("transaction_status = ?", "initiate").
		Where("created_at < ?", fifteenMinutesAgo).
		Find(&orderTicketGroups)

	return orderTicketGroups, result.Error
}

func (r *OrderTicketGroupRepository) FindAllPendingOrders() ([]models.OrderTicketGroup, error) {
	var orderTicketGroups []models.OrderTicketGroup

	// Calculate the time 120 minutes ago from now (in UTC)
	sixtyMinutesAgo := time.Now().UTC().Add(-120 * time.Minute)

	result := r.db.
		Preload("Customer").
		Where("transaction_status = ?", "pending").
		Where("transaction_date < ?", sixtyMinutesAgo).
		Find(&orderTicketGroups)

	return orderTicketGroups, result.Error
}
