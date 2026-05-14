// File: j-ticketing/internal/db/models/rail_menu_ticket_group.go
package models

import (
	"time"
)

// RailMenuTicketGroup represents the rail_menu_ticket_group table
type RailMenuTicketGroup struct {
	RailMenuId    uint      `gorm:"primaryKey;column:rail_menu_id;type:bigint unsigned;not null"`
	TicketGroupId uint      `gorm:"primaryKey;column:ticket_group_id;bigint unsigned:int;not null"`
	CreatedAt     time.Time `gorm:"column:created_at;type:datetime;not null"`
	UpdatedAt     time.Time `gorm:"column:updated_at;type:datetime;not null"`

	// Relationships defined without foreign key constraints
	RailMenu    RailMenu    `gorm:"foreignKey:RailMenuId;references:RailMenuId;constraint:false"`
	TicketGroup TicketGroup `gorm:"foreignKey:TicketGroupId;references:TicketGroupId;constraint:false"`
}

// TableName overrides the table name
func (RailMenuTicketGroup) TableName() string {
	return "rail_menu_ticket_group"
}
