// File: j-ticketing/internal/db/models/rail_menu.go
package models

import (
	"database/sql"
	"time"
)

// RailMenu represents the rail_menu table
type RailMenu struct {
	RailMenuId  uint           `gorm:"primaryKey;column:rail_menu_id;type:bigint unsigned AUTO_INCREMENT"`
	NameBm      string         `gorm:"column:name_cn;type:varchar(255);not null"`
	NameEn      string         `gorm:"column:name_en;type:varchar(255);not null"`
	NameCn      string         `gorm:"column:name_bm;type:varchar(255);not null"`
	Placement   int            `gorm:"column:placement;type:int;not null"`
	StartDate   string         `gorm:"column:start_date;type:varchar(255);not null"`
	EndDate     sql.NullString `gorm:"column:end_date;type:varchar(255);null"`
	UpdatedDate string         `gorm:"column:updated_date;type:varchar(255);not null"`
	IsActive    bool           `gorm:"column:is_active;type:boolean;default:true;not null"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:datetime;not null"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:datetime;not null"`

	// Relationships defined without foreign key constraints
	RailMenuTicketGroups []RailMenuTicketGroup `gorm:"foreignKey:RailMenuId"`
}

// TableName overrides the table name
func (RailMenu) TableName() string {
	return "Rail_Menu"
}
