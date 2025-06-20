// File: j-ticketing/internal/core/services/rail_menu_service.go
package service

import (
	"database/sql"
	"fmt"
	"time"

	dto "j-ticketing/internal/core/dto/rail_menu"
	tgDto "j-ticketing/internal/core/dto/ticket_group"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
)

// RailMenuService handles business logic for rail menu operations
type RailMenuService struct {
	railMenuRepo            *repositories.RailMenuRepository
	railMenuTicketGroupRepo *repositories.RailMenuTicketGroupRepository
	ticketGroupRepo         *repositories.TicketGroupRepository
	tagRepo                 *repositories.TagRepository
}

// NewRailMenuService creates a new rail menu service
func NewRailMenuService(
	railMenuRepo *repositories.RailMenuRepository,
	railMenuTicketGroupRepo *repositories.RailMenuTicketGroupRepository,
	ticketGroupRepo *repositories.TicketGroupRepository,
	tagRepo *repositories.TagRepository,
) *RailMenuService {
	return &RailMenuService{
		railMenuRepo:            railMenuRepo,
		railMenuTicketGroupRepo: railMenuTicketGroupRepo,
		ticketGroupRepo:         ticketGroupRepo,
		tagRepo:                 tagRepo,
	}
}

// GetRailMenusWithTicketGroups retrieves all rail menus with their associated ticket groups
// Filters based on user role - admin roles see all, others see only active and within date range
func (s *RailMenuService) GetRailMenusWithTicketGroups(userRole string) (*dto.RailMenuResponse, error) {
	var railMenus []models.RailMenu
	var err error

	if userRole == "admin" {
		// Admin users see all rail menus
		railMenus, err = s.railMenuRepo.FindAll()
	} else {
		// Non-admin users see only active rail menus within date range
		railMenus, err = s.railMenuRepo.FindActiveAndCurrent()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to fetch rail menus: %w", err)
	}

	// Convert to DTOs
	railMenuDTOs := make([]dto.RailMenuDTO, 0, len(railMenus))
	for _, railMenu := range railMenus {
		railMenuDTO := s.convertToRailMenuDTO(railMenu)
		railMenuDTOs = append(railMenuDTOs, railMenuDTO)
	}

	return &dto.RailMenuResponse{
		RailMenus: railMenuDTOs,
	}, nil
}

// CreateRailMenu creates a new rail menu
func (s *RailMenuService) CreateRailMenu(req *dto.CreateRailMenuRequest) (*dto.CreateRailMenuResponse, error) {
	// Get current Malaysian time
	malaysianTime := getCurrentMalaysianTime()

	// Get the next available placement position
	nextPlacement, err := s.getNextPlacement()
	if err != nil {
		return nil, fmt.Errorf("failed to determine placement position: %w", err)
	}

	// Create the rail menu model
	railMenu := models.RailMenu{
		NameBm:      req.NameBm,
		NameEn:      req.NameEn,
		NameCn:      req.NameCn,
		Placement:   nextPlacement,
		StartDate:   req.StartDate,
		UpdatedDate: malaysianTime,
		IsActive:    true, // Default to active
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Handle optional end date
	if req.EndDate != nil {
		railMenu.EndDate = sql.NullString{String: *req.EndDate, Valid: true}
	}

	// Handle optional is_active
	if req.IsActive != nil {
		railMenu.IsActive = *req.IsActive
	}

	// Create the rail menu
	if err := s.railMenuRepo.Create(&railMenu); err != nil {
		return nil, fmt.Errorf("failed to create rail menu: %w", err)
	}

	return &dto.CreateRailMenuResponse{
		RailMenuId: railMenu.RailMenuId,
		Message:    "Rail menu created successfully",
	}, nil
}

// UpdateRailMenu updates an existing rail menu's basic details
func (s *RailMenuService) UpdateRailMenu(railMenuID uint, req *dto.UpdateRailMenuRequest) (*dto.UpdateRailMenuResponse, error) {
	// Find the existing rail menu
	existingRailMenu, err := s.railMenuRepo.FindByID(railMenuID)
	if err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}

	// Get current Malaysian time
	malaysianTime := getCurrentMalaysianTime()

	// Update the fields
	existingRailMenu.NameBm = req.NameBm
	existingRailMenu.NameEn = req.NameEn
	existingRailMenu.NameCn = req.NameCn
	existingRailMenu.StartDate = req.StartDate
	existingRailMenu.UpdatedDate = malaysianTime
	existingRailMenu.UpdatedAt = time.Now()

	// Handle optional end date
	if req.EndDate != nil {
		existingRailMenu.EndDate = sql.NullString{String: *req.EndDate, Valid: true}
	} else {
		existingRailMenu.EndDate = sql.NullString{Valid: false}
	}

	// Handle optional is_active
	if req.IsActive != nil {
		existingRailMenu.IsActive = *req.IsActive
	}

	// Update the rail menu
	if err := s.railMenuRepo.Update(existingRailMenu); err != nil {
		return nil, fmt.Errorf("failed to update rail menu: %w", err)
	}

	return &dto.UpdateRailMenuResponse{
		Message: "Rail menu updated successfully",
	}, nil
}

// DeleteRailMenu deletes a rail menu and all its associations
func (s *RailMenuService) DeleteRailMenu(req *dto.DeleteRailMenuRequest) (*dto.DeleteRailMenuResponse, *models.RailMenu, error) {
	// Verify rail menu exists
	existingRailMenu, err := s.railMenuRepo.FindByID(req.RailMenuId)
	if err != nil {
		return nil, nil, fmt.Errorf("rail menu not found: %w", err)
	}

	// First, delete all ticket group associations
	if err := s.railMenuTicketGroupRepo.DeleteByRailMenuID(req.RailMenuId); err != nil {
		return nil, existingRailMenu, fmt.Errorf("failed to delete rail menu ticket group associations: %w", err)
	}

	// Then, delete the rail menu itself
	if err := s.railMenuRepo.Delete(req.RailMenuId); err != nil {
		return nil, existingRailMenu, fmt.Errorf("failed to delete rail menu: %w", err)
	}

	return &dto.DeleteRailMenuResponse{
		Message: fmt.Sprintf("Rail menu '%s' deleted successfully", existingRailMenu.NameEn),
	}, existingRailMenu, nil
}

// UpdateAllPlacements updates the placement order of all rail menus
func (s *RailMenuService) UpdateAllPlacements(req *dto.UpdatePlacementRequest) (*dto.UpdatePlacementResponse, error) {
	updatedCount := 0

	// Update each rail menu's placement
	for _, railMenuPlacement := range req.RailMenus {
		err := s.railMenuRepo.UpdatePlacement(railMenuPlacement.RailMenuId, railMenuPlacement.Placement)
		if err != nil {
			return nil, fmt.Errorf("failed to update placement for rail menu ID %d: %w", railMenuPlacement.RailMenuId, err)
		}
		updatedCount++
	}

	return &dto.UpdatePlacementResponse{
		Message:      "Rail menu placements updated successfully",
		UpdatedCount: updatedCount,
	}, nil
}

// AssignTicketGroups assigns ticket groups to a rail menu
func (s *RailMenuService) AssignTicketGroups(railMenuID uint, req *dto.AssignTicketGroupRequest) (*dto.AssignTicketGroupResponse, error) {
	// Verify rail menu exists
	_, err := s.railMenuRepo.FindByID(railMenuID)
	if err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}

	assignedCount := 0

	// Create associations for each ticket group
	for _, ticketGroupID := range req.TicketGroupIds {
		// Check if ticket group exists
		_, err := s.ticketGroupRepo.FindByID(ticketGroupID)
		if err != nil {
			return nil, fmt.Errorf("ticket group ID %d not found: %w", ticketGroupID, err)
		}

		// Check if association already exists
		existing, _ := s.railMenuTicketGroupRepo.FindByRailMenuAndTicketGroup(railMenuID, ticketGroupID)
		if existing != nil {
			continue // Skip if already exists
		}

		// Create new association
		association := models.RailMenuTicketGroup{
			RailMenuId:    railMenuID,
			TicketGroupId: ticketGroupID,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if err := s.railMenuTicketGroupRepo.Create(&association); err != nil {
			return nil, fmt.Errorf("failed to assign ticket group ID %d: %w", ticketGroupID, err)
		}
		assignedCount++
	}

	return &dto.AssignTicketGroupResponse{
		Message:       "Ticket groups assigned successfully",
		AssignedCount: assignedCount,
	}, nil
}

// RemoveTicketGroups removes ticket groups from a rail menu
func (s *RailMenuService) RemoveTicketGroups(railMenuID uint, req *dto.RemoveTicketGroupRequest) (*dto.RemoveTicketGroupResponse, error) {
	// Verify rail menu exists
	_, err := s.railMenuRepo.FindByID(railMenuID)
	if err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}

	removedCount := 0

	// Remove associations for each ticket group
	for _, ticketGroupID := range req.TicketGroupIds {
		// Check if association exists
		existing, err := s.railMenuTicketGroupRepo.FindByRailMenuAndTicketGroup(railMenuID, ticketGroupID)
		if err != nil || existing == nil {
			continue // Skip if doesn't exist
		}

		// Remove the association
		if err := s.railMenuTicketGroupRepo.Delete(railMenuID, ticketGroupID); err != nil {
			return nil, fmt.Errorf("failed to remove ticket group ID %d: %w", ticketGroupID, err)
		}
		removedCount++
	}

	return &dto.RemoveTicketGroupResponse{
		Message:      "Ticket groups removed successfully",
		RemovedCount: removedCount,
	}, nil
}

// convertToRailMenuDTO converts a rail menu model to DTO
func (s *RailMenuService) convertToRailMenuDTO(railMenu models.RailMenu) dto.RailMenuDTO {
	railMenuDTO := dto.RailMenuDTO{
		RailMenuId:   railMenu.RailMenuId,
		NameBm:       railMenu.NameBm,
		NameEn:       railMenu.NameEn,
		NameCn:       railMenu.NameCn,
		Placement:    railMenu.Placement,
		StartDate:    railMenu.StartDate,
		EndDate:      nullStringToPointer(railMenu.EndDate),
		UpdatedDate:  railMenu.UpdatedDate,
		IsActive:     railMenu.IsActive,
		CreatedAt:    railMenu.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    railMenu.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		TicketGroups: make([]tgDto.TicketGroupDTO, 0),
	}

	// Populate the response with ticket groups
	for _, railMenuTicketGroup := range railMenu.RailMenuTicketGroups {
		// Get tags for this ticket group
		tags, err := s.tagRepo.FindByTicketGroupID(railMenuTicketGroup.TicketGroupId)
		if err != nil {
			return railMenuDTO
		}

		// Map tags to DTOs
		tagDTOs := make([]tgDto.TagDTO, 0, len(tags))
		for _, tag := range tags {
			tagDTOs = append(tagDTOs, tgDto.TagDTO{
				TagId:   tag.TagId,
				TagName: tag.TagName,
				TagDesc: tag.TagDesc,
			})
		}

		ticketGroup := railMenuTicketGroup.TicketGroup

		// Create the ticket group DTO
		ticketGroupDTO := tgDto.TicketGroupDTO{
			TicketGroupId:          ticketGroup.TicketGroupId,
			Placement:              ticketGroup.Placement,
			OrderTicketLimit:       ticketGroup.OrderTicketLimit,
			ScanSetting:            ticketGroup.ScanSetting,
			GroupType:              ticketGroup.GroupType,
			GroupNameBm:            ticketGroup.GroupNameBm,
			GroupNameEn:            ticketGroup.GroupNameEn,
			GroupNameCn:            ticketGroup.GroupNameCn,
			GroupDescBm:            ticketGroup.GroupDescBm,
			GroupDescEn:            ticketGroup.GroupDescEn,
			GroupDescCn:            ticketGroup.GroupDescCn,
			GroupRedirectionSpanBm: nullStringToPointer(ticketGroup.GroupRedirectionSpanBm),
			GroupRedirectionSpanEn: nullStringToPointer(ticketGroup.GroupRedirectionSpanEn),
			GroupRedirectionSpanCn: nullStringToPointer(ticketGroup.GroupRedirectionSpanCn),
			GroupRedirectionUrl:    nullStringToPointer(ticketGroup.GroupRedirectionUrl),
			GroupSlot1Bm:           nullStringToPointer(ticketGroup.GroupSlot1Bm),
			GroupSlot1En:           nullStringToPointer(ticketGroup.GroupSlot1En),
			GroupSlot1Cn:           nullStringToPointer(ticketGroup.GroupSlot1Cn),
			GroupSlot2Bm:           nullStringToPointer(ticketGroup.GroupSlot2Bm),
			GroupSlot2En:           nullStringToPointer(ticketGroup.GroupSlot2En),
			GroupSlot2Cn:           nullStringToPointer(ticketGroup.GroupSlot2Cn),
			GroupSlot3Bm:           nullStringToPointer(ticketGroup.GroupSlot3Bm),
			GroupSlot3En:           nullStringToPointer(ticketGroup.GroupSlot3En),
			GroupSlot3Cn:           nullStringToPointer(ticketGroup.GroupSlot3Cn),
			GroupSlot4Bm:           nullStringToPointer(ticketGroup.GroupSlot4Bm),
			GroupSlot4En:           nullStringToPointer(ticketGroup.GroupSlot4En),
			GroupSlot4Cn:           nullStringToPointer(ticketGroup.GroupSlot4Cn),
			PricePrefixBm:          ticketGroup.PricePrefixBm,
			PricePrefixEn:          ticketGroup.PricePrefixEn,
			PricePrefixCn:          ticketGroup.PricePrefixCn,
			PriceSuffixBm:          ticketGroup.PriceSuffixBm,
			PriceSuffixEn:          ticketGroup.PriceSuffixEn,
			PriceSuffixCn:          ticketGroup.PriceSuffixCn,
			AttachmentName:         ticketGroup.AttachmentName,
			AttachmentPath:         ticketGroup.AttachmentPath,
			AttachmentSize:         ticketGroup.AttachmentSize,
			ContentType:            ticketGroup.ContentType,
			UniqueExtension:        ticketGroup.UniqueExtension,
			ActiveStartDate:        nullStringToPointer(ticketGroup.ActiveStartDate),
			ActiveEndDate:          nullStringToPointer(ticketGroup.ActiveEndDate),
			IsActive:               ticketGroup.IsActive,
			Tags:                   tagDTOs,
		}

		railMenuDTO.TicketGroups = append(railMenuDTO.TicketGroups, ticketGroupDTO)
	}

	return railMenuDTO
}

// getCurrentMalaysianTime returns the current time in Malaysian timezone in YYYY-MM-DD format
func getCurrentMalaysianTime() string {
	// Load Malaysian timezone (UTC+8)
	malaysianLocation, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		// Fallback to UTC+8 if location loading fails
		malaysianLocation = time.FixedZone("Malaysia", 8*60*60)
	}

	// Get current time in Malaysian timezone and format as YYYY-MM-DD
	return time.Now().In(malaysianLocation).Format("2006-01-02")
}

// getNextPlacement gets the next available placement position
func (s *RailMenuService) getNextPlacement() (int, error) {
	maxPlacement, err := s.railMenuRepo.GetMaxPlacement()
	if err != nil {
		return 0, fmt.Errorf("failed to get max placement: %w", err)
	}

	// Return next placement (max + 1, or 1 if no records exist)
	return maxPlacement + 1, nil
}
