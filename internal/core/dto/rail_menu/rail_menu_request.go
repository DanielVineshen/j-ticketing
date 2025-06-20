// File: j-ticketing/internal/core/dto/rail_menu/rail_menu_request.go
package dto

// CreateRailMenuRequest represents the request structure for creating a rail menu
type CreateRailMenuRequest struct {
	NameBm    string  `json:"nameBm" validate:"required,min=1,max=255"`
	NameEn    string  `json:"nameEn" validate:"required,min=1,max=255"`
	NameCn    string  `json:"nameCn" validate:"required,min=1,max=255"`
	StartDate string  `json:"startDate" validate:"required"`
	EndDate   *string `json:"endDate,omitempty"`
	IsActive  *bool   `json:"isActive,omitempty"`
}

// UpdateRailMenuRequest represents the request structure for updating a rail menu
type UpdateRailMenuRequest struct {
	RailMenuId uint    `json:"railMenuId" validate:"required"`
	NameBm     string  `json:"nameBm" validate:"required,min=1,max=255"`
	NameEn     string  `json:"nameEn" validate:"required,min=1,max=255"`
	NameCn     string  `json:"nameCn" validate:"required,min=1,max=255"`
	StartDate  string  `json:"startDate" validate:"required"`
	EndDate    *string `json:"endDate,omitempty"`
	IsActive   *bool   `json:"isActive,omitempty"`
}

// UpdatePlacementRequest represents the request structure for updating all rail menu placements
type UpdatePlacementRequest struct {
	RailMenus []RailMenuPlacementDTO `json:"railMenus" validate:"required,dive"`
}

// RailMenuPlacementDTO represents the placement data for a rail menu
type RailMenuPlacementDTO struct {
	RailMenuId uint `json:"railMenuId" validate:"required"`
	Placement  int  `json:"placement" validate:"required,min=1"`
}

// AssignTicketGroupRequest represents the request structure for assigning ticket groups to rail menu
type AssignTicketGroupRequest struct {
	RailMenuId     uint   `json:"railMenuId" validate:"required"`
	TicketGroupIds []uint `json:"ticketGroupIds" validate:"required,dive,min=1"`
}

// RemoveTicketGroupRequest represents the request structure for removing ticket groups from rail menu
type RemoveTicketGroupRequest struct {
	RailMenuId     uint   `json:"railMenuId" validate:"required"`
	TicketGroupIds []uint `json:"ticketGroupIds" validate:"required,dive,min=1"`
}

// DeleteRailMenuRequest represents the request structure for deleting a rail menu
type DeleteRailMenuRequest struct {
	RailMenuId uint `json:"railMenuId" validate:"required"`
}
