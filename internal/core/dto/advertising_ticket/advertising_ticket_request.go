// File: j-ticketing/internal/core/dto/advertising_ticket/advertising_ticket_request.go
package dto

// CreateAdvertisingTicketRequest is the payload for creating a new advertising ticket.
// advertisementType must be one of: brandImage, coupon, editorial, typographic
type CreateAdvertisingTicketRequest struct {
	AdvertisementType string  `json:"advertisementType" validate:"required,oneof=brandImage coupon editorial typographic"`
	Advertiser        string  `json:"advertiser"        validate:"required,min=1,max=255"`
	Color             *string `json:"color,omitempty"`
	Placement         int     `json:"placement"         validate:"required,min=1"`

	TitleBm string `json:"titleBm" validate:"required,min=1,max=255"`
	TitleEn string `json:"titleEn" validate:"required,min=1,max=255"`
	TitleCn string `json:"titleCn" validate:"required,min=1,max=255"`

	HeaderBm string `json:"headerBm" validate:"required,min=1,max=255"`
	HeaderEn string `json:"headerEn" validate:"required,min=1,max=255"`
	HeaderCn string `json:"headerCn" validate:"required,min=1,max=255"`

	DescBm string `json:"descBm" validate:"required"`
	DescEn string `json:"descEn" validate:"required"`
	DescCn string `json:"descCn" validate:"required"`

	ActionButton    *string `json:"actionButton,omitempty"`
	RedirectUrl     *string `json:"redirectUrl,omitempty"`
	ImageUrl        *string `json:"imageUrl,omitempty"`
	ActiveStartDate *string `json:"activeStartDate,omitempty"`
	ActiveEndDate   *string `json:"activeEndDate,omitempty"`
	IsActive        *bool   `json:"isActive,omitempty"`
}

// UpdateAdvertisingTicketRequest is the payload for updating an existing advertising ticket.
// advertisementType must be one of: brandImage, coupon, editorial, typographic
type UpdateAdvertisingTicketRequest struct {
	AdvertisingTicketId uint    `json:"advertisingTicketId" validate:"required"`
	AdvertisementType   string  `json:"advertisementType"   validate:"required,oneof=brandImage coupon editorial typographic"`
	Advertiser          string  `json:"advertiser"          validate:"required,min=1,max=255"`
	Color               *string `json:"color,omitempty"`
	Placement           int     `json:"placement"           validate:"required,min=1"`

	TitleBm string `json:"titleBm" validate:"required,min=1,max=255"`
	TitleEn string `json:"titleEn" validate:"required,min=1,max=255"`
	TitleCn string `json:"titleCn" validate:"required,min=1,max=255"`

	HeaderBm string `json:"headerBm" validate:"required,min=1,max=255"`
	HeaderEn string `json:"headerEn" validate:"required,min=1,max=255"`
	HeaderCn string `json:"headerCn" validate:"required,min=1,max=255"`

	DescBm string `json:"descBm" validate:"required"`
	DescEn string `json:"descEn" validate:"required"`
	DescCn string `json:"descCn" validate:"required"`

	ActionButton    *string `json:"actionButton,omitempty"`
	RedirectUrl     *string `json:"redirectUrl,omitempty"`
	ImageUrl        *string `json:"imageUrl,omitempty"`
	ActiveStartDate *string `json:"activeStartDate,omitempty"`
	ActiveEndDate   *string `json:"activeEndDate,omitempty"`
	IsActive        *bool   `json:"isActive,omitempty"`
}

// DeleteAdvertisingTicketRequest is the payload for deleting an advertising ticket
type DeleteAdvertisingTicketRequest struct {
	AdvertisingTicketId uint `json:"advertisingTicketId" validate:"required"`
}

// AssignAdvertisingTicketRequest links one or more advertising tickets to a rail menu
type AssignAdvertisingTicketRequest struct {
	RailMenuId           uint   `json:"railMenuId"           validate:"required"`
	AdvertisingTicketIds []uint `json:"advertisingTicketIds" validate:"required,dive,min=1"`
}

// RemoveAdvertisingTicketRequest unlinks one or more advertising tickets from a rail menu
type RemoveAdvertisingTicketRequest struct {
	RailMenuId           uint   `json:"railMenuId"           validate:"required"`
	AdvertisingTicketIds []uint `json:"advertisingTicketIds" validate:"required,dive,min=1"`
}
