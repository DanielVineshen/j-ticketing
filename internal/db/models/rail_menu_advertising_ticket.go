// File: j-ticketing/internal/db/models/rail_menu_advertising_ticket.go
package models

import (
	"time"
)

// RailMenuAdvertisingTicket represents the rail_menu_advertising_ticket join table.
type RailMenuAdvertisingTicket struct {
	RailMenuId          uint      `gorm:"primaryKey;column:rail_menu_id;type:bigint;not null"`
	AdvertisingTicketId uint      `gorm:"primaryKey;column:advertising_ticket_id;type:bigint;not null"`
	CreatedAt           time.Time `gorm:"column:created_at;not null"`
	UpdatedAt           time.Time `gorm:"column:updated_at;not null"`

	// Relationships defined without foreign key constraints
	RailMenu          RailMenu          `gorm:"foreignKey:RailMenuId;references:RailMenuId;constraint:false"`
	AdvertisingTicket AdvertisingTicket `gorm:"foreignKey:AdvertisingTicketId;references:AdvertisingTicketId;constraint:false"`
}

// TableName overrides the table name
func (RailMenuAdvertisingTicket) TableName() string {
	return "rail_menu_advertising_ticket"
}
