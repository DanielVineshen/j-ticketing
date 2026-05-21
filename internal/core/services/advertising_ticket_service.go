// File: j-ticketing/internal/core/services/advertising_ticket_service.go
package service

import (
	"database/sql"
	"fmt"
	"time"

	dto "j-ticketing/internal/core/dto/advertising_ticket"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
)

// AdvertisingTicketService handles business logic for advertising tickets
type AdvertisingTicketService struct {
	adTicketRepo         *repositories.AdvertisingTicketRepository
	railMenuAdTicketRepo *repositories.RailMenuAdvertisingTicketRepository
	railMenuRepo         *repositories.RailMenuRepository
}

// NewAdvertisingTicketService creates a new AdvertisingTicketService
func NewAdvertisingTicketService(
	adTicketRepo *repositories.AdvertisingTicketRepository,
	railMenuAdTicketRepo *repositories.RailMenuAdvertisingTicketRepository,
	railMenuRepo *repositories.RailMenuRepository,
) *AdvertisingTicketService {
	return &AdvertisingTicketService{
		adTicketRepo:         adTicketRepo,
		railMenuAdTicketRepo: railMenuAdTicketRepo,
		railMenuRepo:         railMenuRepo,
	}
}

// GetAll retrieves all advertising tickets (admin view — no date filtering)
func (s *AdvertisingTicketService) GetAll() (*dto.AdvertisingTicketListResponse, error) {
	tickets, err := s.adTicketRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch advertising tickets: %w", err)
	}
	dtos := make([]dto.AdvertisingTicketAdminDTO, 0, len(tickets))
	for _, t := range tickets {
		dtos = append(dtos, s.toAdminDTO(t))
	}
	return &dto.AdvertisingTicketListResponse{AdvertisingTickets: dtos}, nil
}

// Create creates a new advertising ticket
func (s *AdvertisingTicketService) Create(req *dto.CreateAdvertisingTicketRequest) (*dto.CreateAdvertisingTicketResponse, error) {
	now := time.Now()
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	ticket := &models.AdvertisingTicket{
		AdvertisementType: models.AdvertisementType(req.AdvertisementType),
		Advertiser:        req.Advertiser,
		Color:             toNullString(req.Color),
		Placement:         req.Placement,
		TitleBm:           req.TitleBm,
		TitleEn:           req.TitleEn,
		TitleCn:           req.TitleCn,
		HeaderBm:          req.HeaderBm,
		HeaderEn:          req.HeaderEn,
		HeaderCn:          req.HeaderCn,
		DescBm:            req.DescBm,
		DescEn:            req.DescEn,
		DescCn:            req.DescCn,
		ActionButton:      toNullString(req.ActionButton),
		RedirectUrl:       toNullString(req.RedirectUrl),
		ImageUrl:          toNullString(req.ImageUrl),
		ActiveStartDate:   toNullString(req.ActiveStartDate),
		ActiveEndDate:     toNullString(req.ActiveEndDate),
		IsActive:          isActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.adTicketRepo.Create(ticket); err != nil {
		return nil, fmt.Errorf("failed to create advertising ticket: %w", err)
	}
	return &dto.CreateAdvertisingTicketResponse{
		AdvertisingTicketId: ticket.AdvertisingTicketId,
		Message:             "Advertising ticket created successfully",
	}, nil
}

// Update modifies an existing advertising ticket
func (s *AdvertisingTicketService) Update(req *dto.UpdateAdvertisingTicketRequest) (*dto.UpdateAdvertisingTicketResponse, error) {
	ticket, err := s.adTicketRepo.FindByID(req.AdvertisingTicketId)
	if err != nil {
		return nil, fmt.Errorf("advertising ticket not found: %w", err)
	}

	ticket.AdvertisementType = models.AdvertisementType(req.AdvertisementType)
	ticket.Advertiser = req.Advertiser
	ticket.Color = toNullString(req.Color)
	ticket.Placement = req.Placement
	ticket.TitleBm = req.TitleBm
	ticket.TitleEn = req.TitleEn
	ticket.TitleCn = req.TitleCn
	ticket.HeaderBm = req.HeaderBm
	ticket.HeaderEn = req.HeaderEn
	ticket.HeaderCn = req.HeaderCn
	ticket.DescBm = req.DescBm
	ticket.DescEn = req.DescEn
	ticket.DescCn = req.DescCn
	ticket.ActionButton = toNullString(req.ActionButton)
	ticket.RedirectUrl = toNullString(req.RedirectUrl)
	ticket.ImageUrl = toNullString(req.ImageUrl)
	ticket.ActiveStartDate = toNullString(req.ActiveStartDate)
	ticket.ActiveEndDate = toNullString(req.ActiveEndDate)
	if req.IsActive != nil {
		ticket.IsActive = *req.IsActive
	}
	ticket.UpdatedAt = time.Now()

	if err := s.adTicketRepo.Update(ticket); err != nil {
		return nil, fmt.Errorf("failed to update advertising ticket: %w", err)
	}
	return &dto.UpdateAdvertisingTicketResponse{Message: "Advertising ticket updated successfully"}, nil
}

// Delete removes an advertising ticket and its rail menu associations
func (s *AdvertisingTicketService) Delete(req *dto.DeleteAdvertisingTicketRequest) (*dto.DeleteAdvertisingTicketResponse, *models.AdvertisingTicket, error) {
	ticket, err := s.adTicketRepo.FindByID(req.AdvertisingTicketId)
	if err != nil {
		return nil, nil, fmt.Errorf("advertising ticket not found: %w", err)
	}
	if err := s.railMenuAdTicketRepo.DeleteByAdvertisingTicketID(req.AdvertisingTicketId); err != nil {
		return nil, ticket, fmt.Errorf("failed to remove rail menu associations: %w", err)
	}
	if err := s.adTicketRepo.Delete(req.AdvertisingTicketId); err != nil {
		return nil, ticket, fmt.Errorf("failed to delete advertising ticket: %w", err)
	}
	return &dto.DeleteAdvertisingTicketResponse{
		Message: fmt.Sprintf("Advertising ticket '%s' deleted successfully", ticket.TitleEn),
	}, ticket, nil
}

// AssignToRailMenu links advertising tickets to a rail menu
func (s *AdvertisingTicketService) AssignToRailMenu(railMenuID uint, req *dto.AssignAdvertisingTicketRequest) (*dto.AssignAdvertisingTicketResponse, error) {
	if _, err := s.railMenuRepo.FindByID(railMenuID); err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}
	assignedCount := 0
	for _, adTicketID := range req.AdvertisingTicketIds {
		if _, err := s.adTicketRepo.FindByID(adTicketID); err != nil {
			return nil, fmt.Errorf("advertising ticket ID %d not found: %w", adTicketID, err)
		}
		if existing, _ := s.railMenuAdTicketRepo.FindByRailMenuAndAdvertisingTicket(railMenuID, adTicketID); existing != nil {
			continue
		}
		assoc := models.RailMenuAdvertisingTicket{
			RailMenuId:          railMenuID,
			AdvertisingTicketId: adTicketID,
			CreatedAt:           time.Now(),
			UpdatedAt:           time.Now(),
		}
		if err := s.railMenuAdTicketRepo.Create(&assoc); err != nil {
			return nil, fmt.Errorf("failed to assign advertising ticket ID %d: %w", adTicketID, err)
		}
		assignedCount++
	}
	return &dto.AssignAdvertisingTicketResponse{Message: "Advertising tickets assigned successfully", AssignedCount: assignedCount}, nil
}

// RemoveFromRailMenu unlinks advertising tickets from a rail menu
func (s *AdvertisingTicketService) RemoveFromRailMenu(railMenuID uint, req *dto.RemoveAdvertisingTicketRequest) (*dto.RemoveAdvertisingTicketResponse, error) {
	if _, err := s.railMenuRepo.FindByID(railMenuID); err != nil {
		return nil, fmt.Errorf("rail menu not found: %w", err)
	}
	removedCount := 0
	for _, adTicketID := range req.AdvertisingTicketIds {
		existing, err := s.railMenuAdTicketRepo.FindByRailMenuAndAdvertisingTicket(railMenuID, adTicketID)
		if err != nil || existing == nil {
			continue
		}
		if err := s.railMenuAdTicketRepo.Delete(railMenuID, adTicketID); err != nil {
			return nil, fmt.Errorf("failed to remove advertising ticket ID %d: %w", adTicketID, err)
		}
		removedCount++
	}
	return &dto.RemoveAdvertisingTicketResponse{Message: "Advertising tickets removed successfully", RemovedCount: removedCount}, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (s *AdvertisingTicketService) toAdminDTO(t models.AdvertisingTicket) dto.AdvertisingTicketAdminDTO {
	base := dto.AdvertisingTicketDTO{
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
	return dto.AdvertisingTicketAdminDTO{
		AdvertisingTicketDTO: base,
		Placement:            t.Placement,
		ActiveStartDate:      nullStringToPointer(t.ActiveStartDate),
		ActiveEndDate:        nullStringToPointer(t.ActiveEndDate),
		CreatedAt:            t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:            t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func toNullString(s *string) sql.NullString {
	if s == nil || *s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: *s, Valid: true}
}
