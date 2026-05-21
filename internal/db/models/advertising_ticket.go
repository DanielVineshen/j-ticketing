// File: j-ticketing/internal/db/models/advertising_ticket.go
package models

import (
	"database/sql"
	"time"
)

// AdvertisementType defines the visual/content format of an advertisement
type AdvertisementType string

const (
	AdvertisementTypeBrandImage  AdvertisementType = "brandImage"
	AdvertisementTypeCoupon      AdvertisementType = "coupon"
	AdvertisementTypeEditorial   AdvertisementType = "editorial"
	AdvertisementTypeTypographic AdvertisementType = "typographic"
)

// AdvertisingTicket represents the advertising_ticket table.
// These are advertisement cards that appear inline alongside ticket groups
// in a rail menu's customer response.
type AdvertisingTicket struct {
	AdvertisingTicketId uint              `gorm:"primaryKey;column:advertising_ticket_id;type:bigint"`
	AdvertisementType   AdvertisementType `gorm:"column:advertisement_type;type:varchar(50);not null"`
	Advertiser          string            `gorm:"column:advertiser;type:varchar(255);not null"`
	Color               sql.NullString    `gorm:"column:color;type:varchar(20);null"` // e.g. "#FF0000"
	Placement           int               `gorm:"column:placement;type:int;not null;default:1"`

	// Multilingual title
	TitleBm string `gorm:"column:title_bm;type:varchar(255);not null"`
	TitleEn string `gorm:"column:title_en;type:varchar(255);not null"`
	TitleCn string `gorm:"column:title_cn;type:varchar(255);not null"`

	// Multilingual header
	HeaderBm string `gorm:"column:header_bm;type:varchar(255);not null"`
	HeaderEn string `gorm:"column:header_en;type:varchar(255);not null"`
	HeaderCn string `gorm:"column:header_cn;type:varchar(255);not null"`

	// Multilingual description
	DescBm string `gorm:"column:desc_bm;type:text;not null"`
	DescEn string `gorm:"column:desc_en;type:text;not null"`
	DescCn string `gorm:"column:desc_cn;type:text;not null"`

	// CTA
	ActionButton sql.NullString `gorm:"column:action_button;type:varchar(255);null"`
	RedirectUrl  sql.NullString `gorm:"column:redirect_url;type:varchar(1024);null"`

	// Image
	ImageUrl sql.NullString `gorm:"column:image_url;type:varchar(1024);null"`

	// Validity window
	ActiveStartDate sql.NullString `gorm:"column:active_start_date;type:varchar(255);null"`
	ActiveEndDate   sql.NullString `gorm:"column:active_end_date;type:varchar(255);null"`

	IsActive  bool      `gorm:"column:is_active;type:boolean;not null;default:true"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	// Relationships
	RailMenuAdvertisingTickets []RailMenuAdvertisingTicket `gorm:"foreignKey:AdvertisingTicketId"`
}

// TableName overrides the table name
func (AdvertisingTicket) TableName() string {
	return "advertising_ticket"
}
