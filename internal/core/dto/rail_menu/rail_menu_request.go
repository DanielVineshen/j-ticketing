// File: j-ticketing/internal/core/dto/rail_menu/rail_menu_request.go
package dto

// CreateRailMenuRequest represents the request structure for creating a rail menu
type CreateRailMenuRequest struct {
	Name      string  `json:"name" validate:"required,min=1,max=255"`
	Placement int     `json:"placement" validate:"required,min=1"`
	StartDate string  `json:"startDate" validate:"required"`
	EndDate   *string `json:"endDate,omitempty"`
	IsActive  *bool   `json:"isActive,omitempty"`
}

// UpdateRailMenuRequest represents the request structure for updating a rail menu
type UpdateRailMenuRequest struct {
	RailMenuId uint    `json:"railMenuId" validate:"required"`
	Name       string  `json:"name" validate:"required,min=1,max=255"`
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

// RailMenuResponse represents the response structure for rail menus
type RailMenuResponse struct {
	RailMenus []RailMenuDTO `json:"railMenus"`
}

// RailMenuDTO represents the data transfer object for a rail menu
type RailMenuDTO struct {
	RailMenuId   uint                     `json:"railMenuId"`
	Name         string                   `json:"name"`
	Placement    int                      `json:"placement"`
	StartDate    string                   `json:"startDate"`
	EndDate      *string                  `json:"endDate,omitempty"`
	UpdatedDate  string                   `json:"updatedDate"`
	IsActive     bool                     `json:"isActive"`
	CreatedAt    string                   `json:"createdAt"`
	UpdatedAt    string                   `json:"updatedAt"`
	TicketGroups []RailMenuTicketGroupDTO `json:"ticketGroups"`
}

// RailMenuTicketGroupDTO represents the ticket group association for rail menu
type RailMenuTicketGroupDTO struct {
	TicketGroupId   uint    `json:"ticketGroupId"`
	GroupNameBm     string  `json:"groupNameBm"`
	GroupNameEn     string  `json:"groupNameEn"`
	GroupNameCn     string  `json:"groupNameCn"`
	GroupDescBm     string  `json:"groupDescBm"`
	GroupDescEn     string  `json:"groupDescEn"`
	GroupDescCn     string  `json:"groupDescCn"`
	Placement       int     `json:"placement"`
	GroupType       string  `json:"groupType"`
	ActiveStartDate string  `json:"activeStartDate"`
	ActiveEndDate   *string `json:"activeEndDate,omitempty"`
}

// CreateRailMenuResponse represents the response structure for creating a rail menu
type CreateRailMenuResponse struct {
	RailMenuId uint   `json:"railMenuId"`
	Message    string `json:"message"`
}

// UpdateRailMenuResponse represents the response structure for updating a rail menu
type UpdateRailMenuResponse struct {
	Message string `json:"message"`
}

// UpdatePlacementResponse represents the response structure for updating placements
type UpdatePlacementResponse struct {
	Message      string `json:"message"`
	UpdatedCount int    `json:"updatedCount"`
}

// AssignTicketGroupResponse represents the response structure for assigning ticket groups
type AssignTicketGroupResponse struct {
	Message       string `json:"message"`
	AssignedCount int    `json:"assignedCount"`
}

// RemoveTicketGroupResponse represents the response structure for removing ticket groups
type RemoveTicketGroupResponse struct {
	Message      string `json:"message"`
	RemovedCount int    `json:"removedCount"`
}
