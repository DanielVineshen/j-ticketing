// File: j-ticketing/internal/db/repositories/report_repository.go
package repositories

import (
	"gorm.io/gorm"
	"j-ticketing/internal/db/models"
	"time"
)

// ReportRepository interface
type ReportRepository interface {
	Create(report *models.Report) error
	FindByID(id uint) (*models.Report, error)
	FindAll() ([]models.Report, error)
	FindByType(reportType string) ([]models.Report, error)
	Update(report *models.Report) error
	SoftDelete(id uint) error
	FindActiveReports() ([]models.Report, error)
	FindByFrequency(frequency string) ([]models.Report, error)
	FindActiveScheduledReports() ([]models.Report, error)
	FindReportsDueForProcessing(frequency string, hoursAgo int) ([]models.Report, error)
	UpdateLastDateSent(reportId uint, lastDateSent string) error
	GetReportStatistics() (map[string]interface{}, error)
}

// ReportRepositoryImpl implements ReportRepository
type ReportRepositoryImpl struct {
	db *gorm.DB
}

// NewReportRepository creates a new report repository
func NewReportRepository(db *gorm.DB) ReportRepository {
	return &ReportRepositoryImpl{db: db}
}

func (r *ReportRepositoryImpl) Create(report *models.Report) error {
	return r.db.Create(report).Error
}

func (r *ReportRepositoryImpl) FindByID(id uint) (*models.Report, error) {
	var report models.Report
	err := r.db.Preload("ReportAttachments").Where("report_id = ? AND is_deleted = ?", id, false).First(&report).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &report, nil
}

func (r *ReportRepositoryImpl) FindAll() ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Preload("ReportAttachments").Where("is_deleted = ?", false).Find(&reports).Error
	return reports, err
}

func (r *ReportRepositoryImpl) FindByType(reportType string) ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Preload("ReportAttachments").Where("type = ? AND is_deleted = ?", reportType, false).Order("report_id DESC").Find(&reports).Error
	return reports, err
}

func (r *ReportRepositoryImpl) Update(report *models.Report) error {
	return r.db.Save(report).Error
}

func (r *ReportRepositoryImpl) SoftDelete(id uint) error {
	return r.db.Model(&models.Report{}).Where("report_id = ?", id).Update("is_deleted", true).Error
}

func (r *ReportRepositoryImpl) FindActiveReports() ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Preload("ReportAttachments").Where("is_deleted = ?", false).Order("report_id DESC").Find(&reports).Error
	return reports, err
}

func (r *ReportRepositoryImpl) FindByFrequency(frequency string) ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Preload("ReportAttachments").Where("frequency = ? AND is_deleted = ?", frequency, false).Order("report_id DESC").Find(&reports).Error
	return reports, err
}

// FindActiveScheduledReports retrieves all active reports that are not one_time
func (r *ReportRepositoryImpl) FindActiveScheduledReports() ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Preload("ReportAttachments").
		Where("is_deleted = ? AND frequency != ?", false, "one_time").
		Find(&reports).Error
	return reports, err
}

// FindReportsDueForProcessing finds reports that might be due based on basic criteria
// This is an optimization method to reduce the number of reports we need to check in detail
func (r *ReportRepositoryImpl) FindReportsDueForProcessing(frequency string, hoursAgo int) ([]models.Report, error) {
	var reports []models.Report
	query := r.db.Preload("ReportAttachments").
		Where("is_deleted = ? AND frequency = ?", false, frequency)

	// Special handling for one_time reports - only get ones that have never been sent
	if frequency == "one_time" {
		query = query.Where("last_date_sent IS NULL")
	} else if hoursAgo > 0 {
		// For recurring reports, filter by last_date_sent or creation time
		timeThreshold := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
		query = query.Where(
			"last_date_sent IS NULL OR last_date_sent < ? OR (last_date_sent IS NULL AND created_at < ?)",
			timeThreshold.Format("2006-01-02 15:04:05"), timeThreshold.Format("2006-01-02 15:04:05"),
		)
	}

	err := query.Find(&reports).Error
	return reports, err
}

// UpdateLastDateSent updates only the last_date_sent field for a report
func (r *ReportRepositoryImpl) UpdateLastDateSent(reportId uint, lastDateSent string) error {
	return r.db.Model(&models.Report{}).
		Where("report_id = ?", reportId).
		Updates(map[string]interface{}{
			"last_date_sent": lastDateSent,
			"updated_at":     time.Now(),
		}).Error
}

// GetReportStatistics returns statistics about scheduled reports
func (r *ReportRepositoryImpl) GetReportStatistics() (map[string]interface{}, error) {
	var stats struct {
		TotalReports     int64 `json:"total_reports"`
		ActiveReports    int64 `json:"active_reports"`
		ScheduledReports int64 `json:"scheduled_reports"`
		OneTimeReports   int64 `json:"one_time_reports"`
		DailyReports     int64 `json:"daily_reports"`
		WeeklyReports    int64 `json:"weekly_reports"`
		MonthlyReports   int64 `json:"monthly_reports"`
		QuarterlyReports int64 `json:"quarterly_reports"`
		AnnualReports    int64 `json:"annual_reports"`
	}

	// Total reports
	r.db.Model(&models.Report{}).Count(&stats.TotalReports)

	// Active reports
	r.db.Model(&models.Report{}).Where("is_deleted = ?", false).Count(&stats.ActiveReports)

	// Scheduled reports (non-one_time)
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency != ?", false, "one_time").Count(&stats.ScheduledReports)

	// By frequency
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency = ?", false, "one_time").Count(&stats.OneTimeReports)
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency = ?", false, "daily").Count(&stats.DailyReports)
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency = ?", false, "weekly").Count(&stats.WeeklyReports)
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency = ?", false, "monthly").Count(&stats.MonthlyReports)
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency = ?", false, "quarterly").Count(&stats.QuarterlyReports)
	r.db.Model(&models.Report{}).Where("is_deleted = ? AND frequency = ?", false, "annual").Count(&stats.AnnualReports)

	return map[string]interface{}{
		"total_reports":     stats.TotalReports,
		"active_reports":    stats.ActiveReports,
		"scheduled_reports": stats.ScheduledReports,
		"one_time_reports":  stats.OneTimeReports,
		"daily_reports":     stats.DailyReports,
		"weekly_reports":    stats.WeeklyReports,
		"monthly_reports":   stats.MonthlyReports,
		"quarterly_reports": stats.QuarterlyReports,
		"annual_reports":    stats.AnnualReports,
	}, nil
}
