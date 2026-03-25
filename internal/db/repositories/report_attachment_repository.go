// File: j-ticketing/internal/db/repositories/report_attachment_repository.go
package repositories

import (
	"j-ticketing/internal/db/models"
	"time"

	"gorm.io/gorm"
)

// ReportAttachmentRepository interface
type ReportAttachmentRepository interface {
	Create(attachment *models.ReportAttachment) error
	FindAll() ([]models.ReportAttachment, error)
	FindByReportID(reportId uint) ([]models.ReportAttachment, error)
	FindByID(id uint) (*models.ReportAttachment, error)
	Delete(id uint) error
	FindByReportAndType(reportId uint, attachmentType string) ([]models.ReportAttachment, error)
	FindPendingEmails(cutoffTime time.Time) ([]models.ReportAttachment, error)
	Update(attachment *models.ReportAttachment) error
	FindByReportAndDateRange(reportId uint, startDate string, endDate string) ([]*models.ReportAttachment, error)
}

// ReportAttachmentRepositoryImpl implements ReportAttachmentRepository
type ReportAttachmentRepositoryImpl struct {
	db *gorm.DB
}

// NewReportAttachmentRepository creates a new report attachment repository
func NewReportAttachmentRepository(db *gorm.DB) ReportAttachmentRepository {
	return &ReportAttachmentRepositoryImpl{db: db}
}

func (r *ReportAttachmentRepositoryImpl) Create(attachment *models.ReportAttachment) error {
	return r.db.Create(attachment).Error
}

func (r *ReportAttachmentRepositoryImpl) FindAll() ([]models.ReportAttachment, error) {
	var attachments []models.ReportAttachment
	err := r.db.Preload("Report").Order("report_attachment_id DESC").Find(&attachments).Error
	return attachments, err
}

func (r *ReportAttachmentRepositoryImpl) FindByReportID(reportId uint) ([]models.ReportAttachment, error) {
	var attachments []models.ReportAttachment
	err := r.db.Preload("Report").Where("report_id = ?", reportId).Find(&attachments).Error
	return attachments, err
}

func (r *ReportAttachmentRepositoryImpl) FindByID(id uint) (*models.ReportAttachment, error) {
	var attachment models.ReportAttachment
	err := r.db.Preload("Report").First(&attachment, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &attachment, nil
}

func (r *ReportAttachmentRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&models.ReportAttachment{}, id).Error
}

func (r *ReportAttachmentRepositoryImpl) FindByReportAndType(reportId uint, attachmentType string) ([]models.ReportAttachment, error) {
	var attachments []models.ReportAttachment
	err := r.db.Preload("Report").Where("report_id = ? AND type = ?", reportId, attachmentType).Find(&attachments).Error
	return attachments, err
}

// FindPendingEmails finds report attachments that haven't been emailed and were created before cutoffTime
func (r *ReportAttachmentRepositoryImpl) FindPendingEmails(cutoffTime time.Time) ([]models.ReportAttachment, error) {
	var attachments []models.ReportAttachment
	err := r.db.Preload("Report").
		Joins("JOIN Report ON Report.report_id = Report_Attachment.report_id").
		Where("Report_Attachment.is_email_sent = ? AND Report_Attachment.created_at < ? AND Report.frequency != 'one_time'", false, cutoffTime).
		Find(&attachments).Error
	return attachments, err
}

//func (r *ReportAttachmentRepositoryImpl) FindPendingEmails(cutoffTime time.Time) ([]models.ReportAttachment, error) {
//	var attachments []models.ReportAttachment
//	err := r.db.Preload("Report").
//		Where("is_email_sent = ? AND created_at < ?", false, cutoffTime).
//		Find(&attachments).Error
//	return attachments, err
//}

// Update updates a report attachment
func (r *ReportAttachmentRepositoryImpl) Update(attachment *models.ReportAttachment) error {
	return r.db.Save(attachment).Error
}

// FindByReportAndDateRange finds attachments for a report matching a date range
// Uses attachment_name since generated_date only stores the generation date, not the data range
func (r *ReportAttachmentRepositoryImpl) FindByReportAndDateRange(reportId uint, startDate string, endDate string) ([]*models.ReportAttachment, error) {
	var attachments []*models.ReportAttachment
	// Filename pattern: "ReportTitle_timestamp_startDate_to_endDate_randomStr.xlsx"
	pattern := "%" + startDate + "_to_" + endDate + "%"
	err := r.db.Where(
		"report_id = ? AND attachment_name LIKE ?",
		reportId,
		pattern,
	).Find(&attachments).Error
	return attachments, err
}
