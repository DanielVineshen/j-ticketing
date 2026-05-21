// File: j-ticketing/internal/db/repositories/rail_menu_advertising_ticket_repository.go
package repositories

import (
	"j-ticketing/internal/db/models"

	"gorm.io/gorm"
)

// RailMenuAdvertisingTicketRepository handles DB operations for the join table
type RailMenuAdvertisingTicketRepository struct {
	db *gorm.DB
}

// NewRailMenuAdvertisingTicketRepository creates a new repository instance
func NewRailMenuAdvertisingTicketRepository(db *gorm.DB) *RailMenuAdvertisingTicketRepository {
	return &RailMenuAdvertisingTicketRepository{db: db}
}

// Create inserts a new association
func (r *RailMenuAdvertisingTicketRepository) Create(assoc *models.RailMenuAdvertisingTicket) error {
	return r.db.Create(assoc).Error
}

// FindByRailMenuID returns all advertising tickets linked to a rail menu,
// eager-loading the AdvertisingTicket record.
func (r *RailMenuAdvertisingTicketRepository) FindByRailMenuID(railMenuID uint) ([]models.RailMenuAdvertisingTicket, error) {
	var assocs []models.RailMenuAdvertisingTicket
	result := r.db.
		Where("rail_menu_id = ?", railMenuID).
		Preload("AdvertisingTicket").
		Find(&assocs)
	return assocs, result.Error
}

// FindByRailMenuAndAdvertisingTicket checks whether a specific association already exists
func (r *RailMenuAdvertisingTicketRepository) FindByRailMenuAndAdvertisingTicket(railMenuID, advertisingTicketID uint) (*models.RailMenuAdvertisingTicket, error) {
	var assoc models.RailMenuAdvertisingTicket
	result := r.db.
		Where("rail_menu_id = ? AND advertising_ticket_id = ?", railMenuID, advertisingTicketID).
		First(&assoc)
	if result.Error != nil {
		return nil, result.Error
	}
	return &assoc, nil
}

// Delete removes a single association
func (r *RailMenuAdvertisingTicketRepository) Delete(railMenuID, advertisingTicketID uint) error {
	return r.db.
		Where("rail_menu_id = ? AND advertising_ticket_id = ?", railMenuID, advertisingTicketID).
		Delete(&models.RailMenuAdvertisingTicket{}).Error
}

// DeleteByRailMenuID removes all associations for a given rail menu
func (r *RailMenuAdvertisingTicketRepository) DeleteByRailMenuID(railMenuID uint) error {
	return r.db.
		Where("rail_menu_id = ?", railMenuID).
		Delete(&models.RailMenuAdvertisingTicket{}).Error
}

// DeleteByAdvertisingTicketID removes all associations for a given advertising ticket
func (r *RailMenuAdvertisingTicketRepository) DeleteByAdvertisingTicketID(advertisingTicketID uint) error {
	return r.db.
		Where("advertising_ticket_id = ?", advertisingTicketID).
		Delete(&models.RailMenuAdvertisingTicket{}).Error
}
