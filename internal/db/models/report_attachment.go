// File: j-ticketing/internal/db/models/report_attachment.go
package models

import (
	"time"
)

// ReportAttachment represents the generated report files
type ReportAttachment struct {
	ReportAttachmentId uint      `json:"reportAttachmentId" gorm:"primaryKey;column:report_attachment_id;type:bigint unsigned AUTO_INCREMENT"`
	ReportId           uint      `json:"reportId" gorm:"column:report_id;type:bigint unsigned;not null"`
	Title              string    `json:"title" gorm:"column:title;type:varchar(255);not null"`
	Type               string    `json:"type" gorm:"column:type;type:varchar(255);not null"`
	EmailTo            string    `json:"emailTo" gorm:"column:email_to;type:varchar(255);not null"`
	AttachmentName     string    `json:"attachmentName" gorm:"column:attachment_name;type:varchar(255);not null"`
	AttachmentPath     string    `json:"attachmentPath" gorm:"column:attachment_path;type:varchar(510);not null"`
	AttachmentSize     int64     `json:"attachmentSize" gorm:"column:attachment_size;type:bigint;not null"`
	ContentType        string    `json:"contentType" gorm:"column:content_type;type:varchar(255);not null"`
	UniqueExtension    string    `json:"uniqueExtension" gorm:"column:unique_extension;type:varchar(255);not null"`
	IsEmailSent        bool      `json:"isEmailSent" gorm:"column:is_email_sent;type:boolean;not null;default:false"`
	GeneratedDate      string    `json:"generated_date" gorm:"column:generated_date;type:varchar(255);null"`
	CreatedAt          time.Time `json:"createdAt" gorm:"column:created_at;type:datetime;not null"`
	UpdatedAt          time.Time `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null"`

	// Relationships
	Report Report `json:"report" gorm:"foreignKey:ReportId"`
}

// TableName overrides the table name
func (ReportAttachment) TableName() string {
	return "report_attachment"
}
