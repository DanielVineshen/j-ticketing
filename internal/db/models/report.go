// File: j-ticketing/internal/db/models/report.go
package models

import (
	"database/sql"
	"time"
)

// Report represents the main report configuration
type Report struct {
	ReportId     uint           `json:"reportId" gorm:"primaryKey;column:report_id;type:bigint unsigned AUTO_INCREMENT"`
	Title        string         `json:"title" gorm:"column:title;type:varchar(255);not null"`
	Type         string         `json:"type" gorm:"column:type;type:varchar(255);not null"`                // onsite_visitors, sales, members, online_visitors
	DataOptions  string         `json:"dataOptions" gorm:"column:data_options;type:varchar(510);not null"` // semicolon-separated
	Frequency    string         `json:"frequency" gorm:"column:frequency;type:varchar(255);not null"`      // one_time, daily, weekly, monthly, quarterly, annual
	EmailTo      string         `json:"emailTo" gorm:"column:email_to;type:varchar(255);null"`
	Desc         sql.NullString `json:"desc" gorm:"column:desc;type:text;not null"`
	Format       string         `json:"format" gorm:"column:format;type:varchar(255);not null"`
	IsDeleted    bool           `json:"isDeleted" gorm:"column:is_deleted;type:boolean;not null;default:false"`
	LastDateSent sql.NullString `json:"last_date_sent" gorm:"column:last_date_sent;type:varchar(255);null"`
	CreatedAt    time.Time      `json:"createdAt" gorm:"column:created_at;type:datetime;not null"`
	UpdatedAt    time.Time      `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null"`

	// Relationships
	ReportAttachments []ReportAttachment `json:"attachments" gorm:"foreignKey:ReportId"`
}

func (Report) TableName() string {
	return "Report"
}
