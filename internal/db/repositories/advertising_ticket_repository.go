// File: j-ticketing/internal/db/repositories/advertising_ticket_repository.go
package repositories

import (
	"j-ticketing/internal/db/models"

	"gorm.io/gorm"
)

// AdvertisingTicketRepository handles database operations for advertising tickets
type AdvertisingTicketRepository struct {
	db *gorm.DB
}

// NewAdvertisingTicketRepository creates a new AdvertisingTicketRepository
func NewAdvertisingTicketRepository(db *gorm.DB) *AdvertisingTicketRepository {
	return &AdvertisingTicketRepository{db: db}
}

// Create inserts a new advertising ticket record
func (r *AdvertisingTicketRepository) Create(ticket *models.AdvertisingTicket) error {
	return r.db.Create(ticket).Error
}

// FindByID retrieves an advertising ticket by primary key
func (r *AdvertisingTicketRepository) FindByID(id uint) (*models.AdvertisingTicket, error) {
	var ticket models.AdvertisingTicket
	result := r.db.First(&ticket, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &ticket, nil
}

// FindAll retrieves all advertising tickets
func (r *AdvertisingTicketRepository) FindAll() ([]models.AdvertisingTicket, error) {
	var tickets []models.AdvertisingTicket
	result := r.db.Order("placement ASC").Find(&tickets)
	return tickets, result.Error
}

// FindActiveAndCurrent retrieves advertising tickets that are active and within their date range
func (r *AdvertisingTicketRepository) FindActiveAndCurrent(currentDate string) ([]models.AdvertisingTicket, error) {
	var tickets []models.AdvertisingTicket
	result := r.db.
		Where("is_active = ?", true).
		Where("active_start_date IS NULL OR active_start_date <= ?", currentDate).
		Where("active_end_date IS NULL OR active_end_date >= ?", currentDate).
		Order("placement ASC").
		Find(&tickets)
	return tickets, result.Error
}

// Update saves changes to an existing advertising ticket
func (r *AdvertisingTicketRepository) Update(ticket *models.AdvertisingTicket) error {
	return r.db.Save(ticket).Error
}

// Delete removes an advertising ticket by ID
func (r *AdvertisingTicketRepository) Delete(id uint) error {
	return r.db.Delete(&models.AdvertisingTicket{}, id).Error
}
