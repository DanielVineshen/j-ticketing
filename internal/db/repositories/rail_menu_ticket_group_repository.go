// File: j-ticketing/internal/db/repositories/rail_menu_ticket_group_repository.go
package repositories

import (
	"j-ticketing/internal/db/models"

	"gorm.io/gorm"
)

// RailMenuTicketGroupRepository handles database operations for rail menu ticket groups
type RailMenuTicketGroupRepository struct {
	db *gorm.DB
}

// NewRailMenuTicketGroupRepository creates a new rail menu ticket group repository
func NewRailMenuTicketGroupRepository(db *gorm.DB) *RailMenuTicketGroupRepository {
	return &RailMenuTicketGroupRepository{db: db}
}

// Create creates a new rail menu ticket group association
func (r *RailMenuTicketGroupRepository) Create(railMenuTicketGroup *models.RailMenuTicketGroup) error {
	return r.db.Create(railMenuTicketGroup).Error
}

// FindByRailMenuID finds all ticket groups associated with a rail menu
func (r *RailMenuTicketGroupRepository) FindByRailMenuID(railMenuID uint) ([]models.RailMenuTicketGroup, error) {
	var railMenuTicketGroups []models.RailMenuTicketGroup
	result := r.db.Where("rail_menu_id = ?", railMenuID).
		Preload("RailMenu").
		Preload("TicketGroup").
		Find(&railMenuTicketGroups)
	return railMenuTicketGroups, result.Error
}

// FindByTicketGroupID finds all rail menus associated with a ticket group
func (r *RailMenuTicketGroupRepository) FindByTicketGroupID(ticketGroupID uint) ([]models.RailMenuTicketGroup, error) {
	var railMenuTicketGroups []models.RailMenuTicketGroup
	result := r.db.Where("ticket_group_id = ?", ticketGroupID).
		Preload("RailMenu").
		Preload("TicketGroup").
		Find(&railMenuTicketGroups)
	return railMenuTicketGroups, result.Error
}

// FindByRailMenuAndTicketGroup finds a specific association
func (r *RailMenuTicketGroupRepository) FindByRailMenuAndTicketGroup(railMenuID, ticketGroupID uint) (*models.RailMenuTicketGroup, error) {
	var railMenuTicketGroup models.RailMenuTicketGroup
	result := r.db.Where("rail_menu_id = ? AND ticket_group_id = ?", railMenuID, ticketGroupID).
		Preload("RailMenu").
		Preload("TicketGroup").
		First(&railMenuTicketGroup)
	if result.Error != nil {
		return nil, result.Error
	}
	return &railMenuTicketGroup, nil
}

// Delete deletes a rail menu ticket group association
func (r *RailMenuTicketGroupRepository) Delete(railMenuID, ticketGroupID uint) error {
	return r.db.Where("rail_menu_id = ? AND ticket_group_id = ?", railMenuID, ticketGroupID).
		Delete(&models.RailMenuTicketGroup{}).Error
}

// DeleteByRailMenuID deletes all associations for a specific rail menu
func (r *RailMenuTicketGroupRepository) DeleteByRailMenuID(railMenuID uint) error {
	return r.db.Where("rail_menu_id = ?", railMenuID).
		Delete(&models.RailMenuTicketGroup{}).Error
}

// DeleteByTicketGroupID deletes all associations for a specific ticket group
func (r *RailMenuTicketGroupRepository) DeleteByTicketGroupID(ticketGroupID uint) error {
	return r.db.Where("ticket_group_id = ?", ticketGroupID).
		Delete(&models.RailMenuTicketGroup{}).Error
}

// FindAll returns all rail menu ticket group associations
func (r *RailMenuTicketGroupRepository) FindAll() ([]models.RailMenuTicketGroup, error) {
	var railMenuTicketGroups []models.RailMenuTicketGroup
	result := r.db.
		Preload("RailMenu").
		Preload("TicketGroup").
		Find(&railMenuTicketGroups)
	return railMenuTicketGroups, result.Error
}

// CreateBatch creates multiple rail menu ticket group associations in a batch
func (r *RailMenuTicketGroupRepository) CreateBatch(railMenuTicketGroups []models.RailMenuTicketGroup) error {
	return r.db.CreateInBatches(railMenuTicketGroups, 100).Error
}
