// File: j-ticketing/internal/core/dto/advertising_ticket/advertising_ticket_response.go
package dto

// AdvertisingTicketDTO is the public representation of an advertisement card.
// It appears inside a rail menu's ticketGroups array with type = "advertisement".
type AdvertisingTicketDTO struct {
	AdvertisementId   uint    `json:"advertisementId"`
	AdvertisementType string  `json:"advertisementType"` // brandImage | coupon | editorial | typographic
	Advertiser        string  `json:"advertiser"`
	Color             *string `json:"color"`
	TitleBm           string  `json:"titleBm"`
	TitleEn           string  `json:"titleEn"`
	TitleCn           string  `json:"titleCn"`
	HeaderBm          string  `json:"headerBm"`
	HeaderEn          string  `json:"headerEn"`
	HeaderCn          string  `json:"headerCn"`
	DescBm            string  `json:"descBm"`
	DescEn            string  `json:"descEn"`
	DescCn            string  `json:"descCn"`
	ActionButton      *string `json:"actionButton"`
	RedirectUrl       *string `json:"redirectUrl"`
	ImageUrl          *string `json:"imageUrl"`
	IsActive          bool    `json:"isActive"`
}

// AdvertisingTicketAdminDTO extends AdvertisingTicketDTO with admin-only fields
type AdvertisingTicketAdminDTO struct {
	AdvertisingTicketDTO
	Placement       int     `json:"placement"`
	ActiveStartDate *string `json:"activeStartDate"`
	ActiveEndDate   *string `json:"activeEndDate"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

// AdvertisingTicketListResponse wraps a list of advertising tickets (admin view)
type AdvertisingTicketListResponse struct {
	AdvertisingTickets []AdvertisingTicketAdminDTO `json:"advertisingTickets"`
}

// CreateAdvertisingTicketResponse is returned after a successful creation
type CreateAdvertisingTicketResponse struct {
	AdvertisingTicketId uint   `json:"advertisingTicketId"`
	Message             string `json:"message"`
}

// UpdateAdvertisingTicketResponse is returned after a successful update
type UpdateAdvertisingTicketResponse struct {
	Message string `json:"message"`
}

// DeleteAdvertisingTicketResponse is returned after a successful deletion
type DeleteAdvertisingTicketResponse struct {
	Message string `json:"message"`
}

// AssignAdvertisingTicketResponse is returned after assigning tickets to a rail menu
type AssignAdvertisingTicketResponse struct {
	Message       string `json:"message"`
	AssignedCount int    `json:"assignedCount"`
}

// RemoveAdvertisingTicketResponse is returned after removing tickets from a rail menu
type RemoveAdvertisingTicketResponse struct {
	Message      string `json:"message"`
	RemovedCount int    `json:"removedCount"`
}
