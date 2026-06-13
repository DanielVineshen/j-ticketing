// File: j-ticketing/internal/core/services/rail_menu_service.go
package service

import (
	"database/sql"
	"fmt"
	"sort"
	"time"

	adDto "j-ticketing/internal/core/dto/advertising_ticket"
	dto "j-ticketing/internal/core/dto/rail_menu"
	tgDto "j-ticketing/internal/core/dto/ticket_group"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
)

// RailMenuService handles business logic for rail menu operations
type RailMenuService struct {
	railMenuRepo            *repositories.RailMenuRepository
	railMenuTicketGroupRepo *repositories.RailMenuTicketGroupRepository
	railMenuAdTicketRepo    *repositories.RailMenuAdvertisingTicketRepository
	ticketGroupRepo         *repositories.TicketGroupRepository
	tagRepo                 *repositories.TagRepository
}

// NewRailMenuService creates a new rail menu service
func NewRailMenuService(
	railMenuRepo *repositories.RailMenuRepository,
	railMenuTicketGroupRepo *repositories.RailMenuTicketGroupRepository,
	railMenuAdTicketRepo *repositories.RailMenuAdvertisingTicketRepository,
	ticketGroupRepo *repositories.TicketGroupRepository,
	tagRepo *repositories.TagRepository,
) *RailMenuService {
	return &RailMenuService{
		railMenuRepo:            railMenuRepo,
		railMenuTicketGroupRepo: railMenuTicketGroupRepo,
		railMenuAdTicketRepo:    railMenuAdTicketRepo,
		ticketGroupRepo:         ticketGroupRepo,
		tagRepo:                 tagRepo,
	}
}

// GetRailMenusWithTicketGroups retrieves all rail menus. Each rail menu's
// ticketGroups field is a unified, placement-sorted slice of both regular
// ticket groups and advertisement cards.
func (s *RailMenuService) GetRailMenusWithTicketGroups(userRole string) (*dto.RailMenuResponse, error) {
	var railMenus []models.RailMenu
	var err error

	if userRole == "admin" {
		railMenus, err = s.railMenuRepo.FindAll()
	} else {
		railMenus, err = s.railMenuRepo.FindActiveAndCurrent()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to fetch rail menus: %w", err)
	}

	currentDate := getCurrentMalaysianTime()

	railMenuDTOs := make([]dto.RailMenuDTO, 0, len(railMenus))
	for _, railMenu := range railMenus {
		railMenuDTO, err := s.convertToRailMenuDTO(railMenu, userRole, currentDate)
		if err != nil {
			return nil, err
		}
		railMenuDTOs = append(railMenuDTOs, railMenuDTO)
	}

	return &dto.RailMenuResponse{RailMenus: railMenuDTOs}, nil
}

// CreateRailMenu creates a new rail menu
func (s *RailMenuService) CreateRailMenu(req *dto.CreateRailMenuRequest) (*dto.CreateRailMenuResponse, error) {
	malaysianTime := getCurrentMalaysianTime()
	nextPlacement, err := s.getNextPlacement()
	if err != nil {
		return nil, fmt.Errorf("failed to determine placement position: %w", err)
	}

	railMenu := models.RailMenu{
		NameBm:      req.NameBm,
		NameEn:      req.NameEn,
		NameCn:      req.NameCn,
		Placement:   nextPlacement,
		StartDate:   req.StartDate,
		UpdatedDate: malaysianTime,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if req.EndDate != nil {
		railMenu.EndDate = sql.NullString{String: *req.EndDate, Valid: true}
	}
	if req.IsActive != nil {
		railMenu.IsActive = *req.IsActive
	}

	if err := s.railMenuRepo.Create(&railMenu); err != nil {
		return nil, fmt.Errorf("failed to create rail menu: %w", err)
	}
	return &dto.CreateRailMenuResponse{RailMenuId: railMenu.RailMenuId, Message: "Rail menu created successfully"}, nil
}

// UpdateRailMenu updates an existing rail menu's basic details
func (s *RailMenuService) UpdateRailMenu(railMenuID uint, req *dto.UpdateRailMenuRequest) (*dto.UpdateRailMenuResponse, error) {
	existingRailMenu, err := s.railMenuRepo.FindByID(railMenuID)
	if err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}

	malaysianTime := getCurrentMalaysianTime()
	existingRailMenu.NameBm = req.NameBm
	existingRailMenu.NameEn = req.NameEn
	existingRailMenu.NameCn = req.NameCn
	existingRailMenu.StartDate = req.StartDate
	existingRailMenu.UpdatedDate = malaysianTime
	existingRailMenu.UpdatedAt = time.Now()
	if req.EndDate != nil {
		existingRailMenu.EndDate = sql.NullString{String: *req.EndDate, Valid: true}
	} else {
		existingRailMenu.EndDate = sql.NullString{Valid: false}
	}
	if req.IsActive != nil {
		existingRailMenu.IsActive = *req.IsActive
	}

	if err := s.railMenuRepo.Update(existingRailMenu); err != nil {
		return nil, fmt.Errorf("failed to update rail menu: %w", err)
	}
	return &dto.UpdateRailMenuResponse{Message: "Rail menu updated successfully"}, nil
}

// DeleteRailMenu deletes a rail menu and all its associations
func (s *RailMenuService) DeleteRailMenu(req *dto.DeleteRailMenuRequest) (*dto.DeleteRailMenuResponse, *models.RailMenu, error) {
	existingRailMenu, err := s.railMenuRepo.FindByID(req.RailMenuId)
	if err != nil {
		return nil, nil, fmt.Errorf("rail menu not found: %w", err)
	}
	if err := s.railMenuTicketGroupRepo.DeleteByRailMenuID(req.RailMenuId); err != nil {
		return nil, existingRailMenu, fmt.Errorf("failed to delete rail menu ticket group associations: %w", err)
	}
	if err := s.railMenuAdTicketRepo.DeleteByRailMenuID(req.RailMenuId); err != nil {
		return nil, existingRailMenu, fmt.Errorf("failed to delete rail menu advertising ticket associations: %w", err)
	}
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
	for _, railMenuPlacement := range req.RailMenus {
		if err := s.railMenuRepo.UpdatePlacement(railMenuPlacement.RailMenuId, railMenuPlacement.Placement); err != nil {
			return nil, fmt.Errorf("failed to update placement for rail menu ID %d: %w", railMenuPlacement.RailMenuId, err)
		}
		updatedCount++
	}
	return &dto.UpdatePlacementResponse{Message: "Rail menu placements updated successfully", UpdatedCount: updatedCount}, nil
}

// AssignTicketGroups assigns ticket groups to a rail menu
func (s *RailMenuService) AssignTicketGroups(railMenuID uint, req *dto.AssignTicketGroupRequest) (*dto.AssignTicketGroupResponse, error) {
	if _, err := s.railMenuRepo.FindByID(railMenuID); err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}
	assignedCount := 0
	for _, ticketGroupID := range req.TicketGroupIds {
		if _, err := s.ticketGroupRepo.FindByID(ticketGroupID); err != nil {
			return nil, fmt.Errorf("ticket group ID %d not found: %w", ticketGroupID, err)
		}
		if existing, _ := s.railMenuTicketGroupRepo.FindByRailMenuAndTicketGroup(railMenuID, ticketGroupID); existing != nil {
			continue
		}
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
	return &dto.AssignTicketGroupResponse{Message: "Ticket groups assigned successfully", AssignedCount: assignedCount}, nil
}

// RemoveTicketGroups removes ticket groups from a rail menu
func (s *RailMenuService) RemoveTicketGroups(railMenuID uint, req *dto.RemoveTicketGroupRequest) (*dto.RemoveTicketGroupResponse, error) {
	if _, err := s.railMenuRepo.FindByID(railMenuID); err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}
	removedCount := 0
	for _, ticketGroupID := range req.TicketGroupIds {
		existing, err := s.railMenuTicketGroupRepo.FindByRailMenuAndTicketGroup(railMenuID, ticketGroupID)
		if err != nil || existing == nil {
			continue
		}
		if err := s.railMenuTicketGroupRepo.Delete(railMenuID, ticketGroupID); err != nil {
			return nil, fmt.Errorf("failed to remove ticket group ID %d: %w", ticketGroupID, err)
		}
		removedCount++
	}
	return &dto.RemoveTicketGroupResponse{Message: "Ticket groups removed successfully", RemovedCount: removedCount}, nil
}

// ── private helpers ───────────────────────────────────────────────────────────

// convertToRailMenuDTO builds a RailMenuDTO whose TicketGroups is a single
// placement-sorted slice mixing regular tickets and advertisement cards.
func (s *RailMenuService) convertToRailMenuDTO(railMenu models.RailMenu, userRole string, currentDate string) (dto.RailMenuDTO, error) {
	isAdmin := userRole == "admin"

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
		TicketGroups: make([]dto.RailMenuTicketGroupItem, 0),
	}

	// ── 1. Regular ticket groups ──────────────────────────────────────────────
	for _, railMenuTicketGroup := range railMenu.RailMenuTicketGroups {
		tags, err := s.tagRepo.FindByTicketGroupID(railMenuTicketGroup.TicketGroupId)
		if err != nil {
			return railMenuDTO, fmt.Errorf("failed to fetch tags for ticket group %d: %w", railMenuTicketGroup.TicketGroupId, err)
		}
		tagDTOs := make([]tgDto.TagDTO, 0, len(tags))
		for _, tag := range tags {
			tagDTOs = append(tagDTOs, tgDto.TagDTO{TagId: tag.TagId, TagName: tag.TagName, TagDesc: tag.TagDesc})
		}

		tg := railMenuTicketGroup.TicketGroup
		detail := tgDto.TicketGroupDTO{
			TicketGroupId:          tg.TicketGroupId,
			Placement:              tg.Placement,
			OrderTicketLimit:       tg.OrderTicketLimit,
			ScanSetting:            tg.ScanSetting,
			GroupType:              tg.GroupType,
			GroupNameBm:            tg.GroupNameBm,
			GroupNameEn:            tg.GroupNameEn,
			GroupNameCn:            tg.GroupNameCn,
			GroupDescBm:            tg.GroupDescBm,
			GroupDescEn:            tg.GroupDescEn,
			GroupDescCn:            tg.GroupDescCn,
			GroupSubtextBm:         nullStringToPointer(tg.GroupSubtextBm),
			GroupSubtextEn:         nullStringToPointer(tg.GroupSubtextEn),
			GroupSubtextCn:         nullStringToPointer(tg.GroupSubtextCn),
			GroupRedirectionSpanBm: nullStringToPointer(tg.GroupRedirectionSpanBm),
			GroupRedirectionSpanEn: nullStringToPointer(tg.GroupRedirectionSpanEn),
			GroupRedirectionSpanCn: nullStringToPointer(tg.GroupRedirectionSpanCn),
			GroupRedirectionUrl:    nullStringToPointer(tg.GroupRedirectionUrl),
			GroupSlot1Bm:           nullStringToPointer(tg.GroupSlot1Bm),
			GroupSlot1En:           nullStringToPointer(tg.GroupSlot1En),
			GroupSlot1Cn:           nullStringToPointer(tg.GroupSlot1Cn),
			GroupSlot2Bm:           nullStringToPointer(tg.GroupSlot2Bm),
			GroupSlot2En:           nullStringToPointer(tg.GroupSlot2En),
			GroupSlot2Cn:           nullStringToPointer(tg.GroupSlot2Cn),
			GroupSlot3Bm:           nullStringToPointer(tg.GroupSlot3Bm),
			GroupSlot3En:           nullStringToPointer(tg.GroupSlot3En),
			GroupSlot3Cn:           nullStringToPointer(tg.GroupSlot3Cn),
			GroupSlot4Bm:           nullStringToPointer(tg.GroupSlot4Bm),
			GroupSlot4En:           nullStringToPointer(tg.GroupSlot4En),
			GroupSlot4Cn:           nullStringToPointer(tg.GroupSlot4Cn),
			PricePrefixBm:          tg.PricePrefixBm,
			PricePrefixEn:          tg.PricePrefixEn,
			PricePrefixCn:          tg.PricePrefixCn,
			PriceSuffixBm:          tg.PriceSuffixBm,
			PriceSuffixEn:          tg.PriceSuffixEn,
			PriceSuffixCn:          tg.PriceSuffixCn,
			AttachmentName:         tg.AttachmentName,
			AttachmentPath:         tg.AttachmentPath,
			AttachmentSize:         tg.AttachmentSize,
			ContentType:            tg.ContentType,
			UniqueExtension:        tg.UniqueExtension,
			ActiveStartDate:        nullStringToPointer(tg.ActiveStartDate),
			ActiveEndDate:          nullStringToPointer(tg.ActiveEndDate),
			IsActive:               tg.IsActive,
			Tags:                   tagDTOs,
		}

		railMenuDTO.TicketGroups = append(railMenuDTO.TicketGroups, dto.RailMenuTicketGroupItem{
			Type:      "ticket",
			Placement: tg.Placement,
			Detail:    detail,
		})
	}

	// ── 2. Advertisement cards ────────────────────────────────────────────────
	adAssocs, err := s.railMenuAdTicketRepo.FindByRailMenuID(railMenu.RailMenuId)
	if err != nil {
		return railMenuDTO, fmt.Errorf("failed to fetch advertising tickets for rail menu %d: %w", railMenu.RailMenuId, err)
	}

	for _, assoc := range adAssocs {
		t := assoc.AdvertisingTicket

		// Customer-side: apply active + date-range filter
		if !isAdmin {
			if !t.IsActive {
				continue
			}
			if t.ActiveStartDate.Valid && t.ActiveStartDate.String > currentDate {
				continue
			}
			if t.ActiveEndDate.Valid && t.ActiveEndDate.String < currentDate {
				continue
			}
		}

		detail := adDto.AdvertisingTicketDTO{
			AdvertisementId:   t.AdvertisingTicketId,
			AdvertisementType: string(t.AdvertisementType),
			Advertiser:        t.Advertiser,
			Color:             nullStringToPointer(t.Color),
			TitleBm:           t.TitleBm,
			TitleEn:           t.TitleEn,
			TitleCn:           t.TitleCn,
			HeaderBm:          t.HeaderBm,
			HeaderEn:          t.HeaderEn,
			HeaderCn:          t.HeaderCn,
			DescBm:            t.DescBm,
			DescEn:            t.DescEn,
			DescCn:            t.DescCn,
			ActionButton:      nullStringToPointer(t.ActionButton),
			RedirectUrl:       nullStringToPointer(t.RedirectUrl),
			ImageUrl:          nullStringToPointer(t.ImageUrl),
			IsActive:          t.IsActive,
		}

		railMenuDTO.TicketGroups = append(railMenuDTO.TicketGroups, dto.RailMenuTicketGroupItem{
			Type:      "advertisement",
			Placement: t.Placement,
			Detail:    detail,
		})
	}

	// ── 3. Sort unified list by placement ascending ───────────────────────────
	sort.Slice(railMenuDTO.TicketGroups, func(i, j int) bool {
		return railMenuDTO.TicketGroups[i].Placement < railMenuDTO.TicketGroups[j].Placement
	})

	return railMenuDTO, nil
}

// getCurrentMalaysianTime returns the current date in Malaysian timezone (YYYY-MM-DD)
func getCurrentMalaysianTime() string {
	malaysianLocation, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		malaysianLocation = time.FixedZone("Malaysia", 8*60*60)
	}
	return time.Now().In(malaysianLocation).Format("2006-01-02")
}

// getNextPlacement gets the next available placement position
func (s *RailMenuService) getNextPlacement() (int, error) {
	maxPlacement, err := s.railMenuRepo.GetMaxPlacement()
	if err != nil {
		return 0, fmt.Errorf("failed to get max placement: %w", err)
	}
	return maxPlacement + 1, nil
}
