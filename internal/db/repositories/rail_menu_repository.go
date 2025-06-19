// File: j-ticketing/internal/db/repositories/rail_menu_repository.go
package repositories

import (
	"j-ticketing/internal/db/models"
	"time"

	"gorm.io/gorm"
)

// RailMenuRepository handles database operations for rail menus
type RailMenuRepository struct {
	db *gorm.DB
}

// NewRailMenuRepository creates a new rail menu repository
func NewRailMenuRepository(db *gorm.DB) *RailMenuRepository {
	return &RailMenuRepository{db: db}
}

// Create creates a new rail menu
func (r *RailMenuRepository) Create(railMenu *models.RailMenu) error {
	return r.db.Create(railMenu).Error
}

// FindByID finds a rail menu by ID
func (r *RailMenuRepository) FindByID(id uint) (*models.RailMenu, error) {
	var railMenu models.RailMenu
	result := r.db.Where("rail_menu_id = ?", id).
		Preload("RailMenuTicketGroups").
		Preload("RailMenuTicketGroups.TicketGroup").
		First(&railMenu)
	if result.Error != nil {
		return nil, result.Error
	}
	return &railMenu, nil
}

// FindAll returns all rail menus
func (r *RailMenuRepository) FindAll() ([]models.RailMenu, error) {
	var railMenus []models.RailMenu
	result := r.db.
		Preload("RailMenuTicketGroups").
		Preload("RailMenuTicketGroups.TicketGroup").
		Order("placement ASC").
		Find(&railMenus)
	return railMenus, result.Error
}

// FindAllActive returns all active rail menus
func (r *RailMenuRepository) FindAllActive() ([]models.RailMenu, error) {
	var railMenus []models.RailMenu
	result := r.db.Where("is_active = ?", true).
		Preload("RailMenuTicketGroups").
		Preload("RailMenuTicketGroups.TicketGroup").
		Order("placement ASC").
		Find(&railMenus)
	return railMenus, result.Error
}

// Update updates a rail menu
func (r *RailMenuRepository) Update(railMenu *models.RailMenu) error {
	return r.db.Save(railMenu).Error
}

// Delete deletes a rail menu
func (r *RailMenuRepository) Delete(id uint) error {
	return r.db.Delete(&models.RailMenu{}, "rail_menu_id = ?", id).Error
}

// UpdatePlacement updates the placement order of rail menus
func (r *RailMenuRepository) UpdatePlacement(railMenuID uint, newPlacement int) error {
	return r.db.Model(&models.RailMenu{}).
		Where("rail_menu_id = ?", railMenuID).
		Update("placement", newPlacement).Error
}

// FindByPlacement finds a rail menu by placement order
func (r *RailMenuRepository) FindByPlacement(placement int) (*models.RailMenu, error) {
	var railMenu models.RailMenu
	result := r.db.Where("placement = ?", placement).First(&railMenu)
	if result.Error != nil {
		return nil, result.Error
	}
	return &railMenu, nil
}

// FindByDateRange finds rail menus within a date range
func (r *RailMenuRepository) FindByDateRange(startDate, endDate string) ([]models.RailMenu, error) {
	var railMenus []models.RailMenu
	result := r.db.Where("start_date >= ? AND end_date <= ?", startDate, endDate).
		Preload("RailMenuTicketGroups").
		Preload("RailMenuTicketGroups.TicketGroup").
		Order("placement ASC").
		Find(&railMenus)
	return railMenus, result.Error
}

// FindActiveAndCurrent finds active rail menus that are currently valid (within date range)
func (r *RailMenuRepository) FindActiveAndCurrent() ([]models.RailMenu, error) {
	// Get current date in Malaysian timezone
	malaysianLocation, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		malaysianLocation = time.FixedZone("Malaysia", 8*60*60)
	}
	currentDate := time.Now().In(malaysianLocation).Format("2006-01-02")

	var railMenus []models.RailMenu
	result := r.db.Where("is_active = ?", true).
		Where("start_date <= ?", currentDate).
		Where("(end_date IS NULL OR end_date >= ?)", currentDate).
		Preload("RailMenuTicketGroups").
		Preload("RailMenuTicketGroups.TicketGroup").
		Order("placement ASC").
		Find(&railMenus)
	return railMenus, result.Error
}

// GetMaxPlacement returns the highest placement number
func (r *RailMenuRepository) GetMaxPlacement() (int, error) {
	var maxPlacement int
	result := r.db.Model(&models.RailMenu{}).
		Select("COALESCE(MAX(placement), 0)").
		Scan(&maxPlacement)
	return maxPlacement, result.Error
}
