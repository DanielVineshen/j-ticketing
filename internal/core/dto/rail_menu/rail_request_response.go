package dto

import dto "j-ticketing/internal/core/dto/ticket_group"

// RailMenuResponse represents the response structure for rail menus
type RailMenuResponse struct {
	RailMenus []RailMenuDTO `json:"railMenus"`
}

// RailMenuDTO represents the data transfer object for a rail menu
type RailMenuDTO struct {
	RailMenuId   uint                 `json:"railMenuId"`
	NameBm       string               `json:"nameBm"`
	NameEn       string               `json:"nameEn"`
	NameCn       string               `json:"nameCn"`
	Placement    int                  `json:"placement"`
	StartDate    string               `json:"startDate"`
	EndDate      *string              `json:"endDate"`
	UpdatedDate  string               `json:"updatedDate"`
	IsActive     bool                 `json:"isActive"`
	CreatedAt    string               `json:"createdAt"`
	UpdatedAt    string               `json:"updatedAt"`
	TicketGroups []dto.TicketGroupDTO `json:"ticketGroups"`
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

// DeleteRailMenuResponse represents the response structure for deleting a rail menu
type DeleteRailMenuResponse struct {
	Message string `json:"message"`
}
