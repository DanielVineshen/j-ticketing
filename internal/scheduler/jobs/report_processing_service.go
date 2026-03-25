// File: j-ticketing/internal/scheduler/jobs/report_processing_service.go
package jobs

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dto "j-ticketing/internal/core/dto/report"
	services "j-ticketing/internal/core/services"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/email"
	"j-ticketing/pkg/utils"
)

// ReportProcessingService handles processing of scheduled reports
type ReportProcessingService struct {
	reportService        *services.ReportService
	reportRepo           repositories.ReportRepository
	reportAttachmentRepo repositories.ReportAttachmentRepository
	emailService         email.EmailService
}

// NewReportProcessingService creates a new ReportProcessingService
func NewReportProcessingService(
	reportService *services.ReportService,
	reportRepo repositories.ReportRepository,
	reportAttachmentRepo repositories.ReportAttachmentRepository,
	emailService email.EmailService,
) *ReportProcessingService {
	return &ReportProcessingService{
		reportService:        reportService,
		reportRepo:           reportRepo,
		reportAttachmentRepo: reportAttachmentRepo,
		emailService:         emailService,
	}
}

// ProcessScheduledReports processes all reports that are due for sending
func (s *ReportProcessingService) ProcessScheduledReports() (int, error) {
	log.Printf("Starting scheduled report processing")

	// Get current time in Malaysia timezone
	currentTime, err := utils.GetCurrentMalaysiaTime()
	if err != nil {
		return 0, fmt.Errorf("failed to get current Malaysia time: %w", err)
	}

	// Log report statistics for monitoring
	stats, err := s.reportRepo.GetReportStatistics()
	if err != nil {
		log.Printf("Warning: Failed to get report statistics: %v", err)
	} else {
		log.Printf("Report Statistics: %+v", stats)
	}

	processedCount := 0

	// Process each frequency type separately using optimized queries
	frequencies := []string{"one_time", "daily", "weekly", "monthly", "quarterly", "annual"}

	for _, frequency := range frequencies {
		count, err := s.processReportsByFrequency(frequency, currentTime)
		if err != nil {
			log.Printf("Error processing %s reports: %v", frequency, err)
			continue
		}
		if count > 0 {
			log.Printf("Processed %d %s reports", count, frequency)
		}
		processedCount += count
	}

	log.Printf("Completed scheduled report processing. Total processed: %d reports", processedCount)
	return processedCount, nil
}

// processReportsByFrequency processes reports for a specific frequency
func (s *ReportProcessingService) processReportsByFrequency(frequency string, currentTime time.Time) (int, error) {
	// Use optimized method to get potentially due reports based on frequency
	hoursAgo := s.getHoursAgoThreshold(frequency)
	reports, err := s.reportRepo.FindReportsDueForProcessing(frequency, hoursAgo)
	if err != nil {
		return 0, fmt.Errorf("failed to find %s reports due for processing: %w", frequency, err)
	}

	log.Printf("Found %d potentially due %s reports to check", len(reports), frequency)

	processedCount := 0

	for _, report := range reports {
		// Double-check if report is actually due for sending (precise logic)
		shouldSend, err := s.shouldSendReport(&report, currentTime)
		if err != nil {
			log.Printf("Error checking if report %d should be sent: %v", report.ReportId, err)
			continue
		}

		if shouldSend {
			err := s.generateAndSendReport(&report, currentTime)
			if err != nil {
				log.Printf("Error generating and sending report %d: %v", report.ReportId, err)
				continue
			}
			processedCount++
		}
	}

	return processedCount, nil
}

// getHoursAgoThreshold returns the appropriate threshold for database filtering
func (s *ReportProcessingService) getHoursAgoThreshold(frequency string) int {
	switch frequency {
	case "one_time":
		return 0 // No time threshold - we only care about null last_date_sent
	case "daily":
		return 20 // Check reports not sent in last 20 hours
	case "weekly":
		return 144 // 6 days in hours
	case "monthly":
		return 600 // 25 days in hours
	case "quarterly":
		return 1920 // 80 days in hours
	case "annual":
		return 8640 // 360 days in hours
	default:
		return 24 // Default to 24 hours
	}
}

// shouldSendReport determines if a report should be sent based on its frequency and last sent date
func (s *ReportProcessingService) shouldSendReport(report *models.Report, currentTime time.Time) (bool, error) {
	// Special handling for one_time reports
	if report.Frequency == "one_time" {
		// Send if never sent before (last_date_sent is null)
		if !report.LastDateSent.Valid {
			log.Printf("One-time report %d (%s) has never been sent - scheduling for immediate send",
				report.ReportId, report.Title)
			return true, nil
		}
		// If already sent, never send again
		log.Printf("One-time report %d (%s) was already sent on %s - skipping",
			report.ReportId, report.Title, report.LastDateSent.String)
		return false, nil
	}

	// For recurring reports, use existing logic
	// If never sent before, check if it's time to send based on frequency
	if !report.LastDateSent.Valid {
		return s.isTimeToSendFirstTime(report, currentTime)
	}

	// Parse last sent date
	lastSentTime, err := time.Parse(utils.FullDateTimeFormat, report.LastDateSent.String)
	if err != nil {
		log.Printf("Warning: Invalid last_date_sent format for report %d: %s", report.ReportId, report.LastDateSent.String)
		// If we can't parse the date, treat it as never sent
		return s.isTimeToSendFirstTime(report, currentTime)
	}

	// Convert to Malaysia timezone
	lastSentTime, err = utils.ToMalaysiaTime(lastSentTime)
	if err != nil {
		return false, fmt.Errorf("failed to convert last sent time to Malaysia timezone: %w", err)
	}

	// Check if enough time has passed based on frequency
	return s.hasEnoughTimePassed(report.Frequency, lastSentTime, currentTime), nil
}

// isTimeToSendFirstTime determines if it's appropriate to send a report for the first time
func (s *ReportProcessingService) isTimeToSendFirstTime(report *models.Report, currentTime time.Time) (bool, error) {
	switch report.Frequency {
	case "one_time":
		// One-time reports should be sent immediately when never sent before
		return true, nil
	case "daily":
		// Send daily reports once per day, prefer morning hours (8 AM)
		return currentTime.Hour() >= 8 && currentTime.Hour() < 9, nil
	case "weekly":
		// Send weekly reports on Monday mornings
		return currentTime.Weekday() == time.Monday && currentTime.Hour() >= 8 && currentTime.Hour() < 9, nil
	case "monthly":
		// Send monthly reports on the 1st of the month
		return currentTime.Day() == 1 && currentTime.Hour() >= 8 && currentTime.Hour() < 9, nil
	case "quarterly":
		// Send quarterly reports on the 1st day of quarters (Jan, Apr, Jul, Oct)
		month := currentTime.Month()
		isQuarterStart := month == 1 || month == 4 || month == 7 || month == 10
		return isQuarterStart && currentTime.Day() == 1 && currentTime.Hour() >= 8 && currentTime.Hour() < 9, nil
	case "annual":
		// Send annual reports on January 1st
		return currentTime.Month() == 1 && currentTime.Day() == 1 && currentTime.Hour() >= 8 && currentTime.Hour() < 9, nil
	default:
		return false, fmt.Errorf("unknown frequency: %s", report.Frequency)
	}
}

// hasEnoughTimePassed checks if enough time has passed since the last report was sent
func (s *ReportProcessingService) hasEnoughTimePassed(frequency string, lastSent, currentTime time.Time) bool {
	switch frequency {
	case "daily":
		// Send if it's been more than 23 hours and it's a new day
		return currentTime.Sub(lastSent) >= 23*time.Hour &&
			!s.isSameDay(lastSent, currentTime)
	case "weekly":
		// Send if it's been more than 6 days and it's Monday
		return currentTime.Sub(lastSent) >= 6*24*time.Hour &&
			currentTime.Weekday() == time.Monday &&
			!s.isSameWeek(lastSent, currentTime)
	case "monthly":
		// Send if it's been more than 25 days and it's a new month
		return currentTime.Sub(lastSent) >= 25*24*time.Hour &&
			!s.isSameMonth(lastSent, currentTime)
	case "quarterly":
		// Send if it's been more than 80 days and it's a new quarter
		return currentTime.Sub(lastSent) >= 80*24*time.Hour &&
			!s.isSameQuarter(lastSent, currentTime)
	case "annual":
		// Send if it's been more than 360 days and it's a new year
		return currentTime.Sub(lastSent) >= 360*24*time.Hour &&
			lastSent.Year() != currentTime.Year()
	default:
		return false
	}
}

// Helper functions to compare time periods
func (s *ReportProcessingService) isSameDay(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && t1.Month() == t2.Month() && t1.Day() == t2.Day()
}

func (s *ReportProcessingService) isSameWeek(t1, t2 time.Time) bool {
	year1, week1 := t1.ISOWeek()
	year2, week2 := t2.ISOWeek()
	return year1 == year2 && week1 == week2
}

func (s *ReportProcessingService) isSameMonth(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && t1.Month() == t2.Month()
}

func (s *ReportProcessingService) isSameQuarter(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && s.getQuarter(t1) == s.getQuarter(t2)
}

func (s *ReportProcessingService) getQuarter(t time.Time) int {
	month := int(t.Month())
	return (month-1)/3 + 1
}

// The decision tree on each 30-min run is now:
// Attachments exist for this date range?
// ├── No                    → GenerateReport()
// └── Yes
//    ├── All email sent?
//    │   └── Yes           → updateLastDateSent() only, done
//    └── Not all sent
//        ├── All files on disk?
//        │   ├── Yes       → skip GenerateReport(), retry email only
//        │   └── No        → regenerate everything (files were deleted)

// generateAndSendReport generates and sends a report, then updates the last_date_sent
func (s *ReportProcessingService) generateAndSendReport(report *models.Report, currentTime time.Time) error {
	log.Printf("Generating and sending report %d (%s) - %s", report.ReportId, report.Title, report.Frequency)

	startDate, endDate := s.calculateDateRange(report.Frequency, currentTime)

	// Check if attachments already exist for this report + date range
	// to avoid duplicate file generation on retries
	existingAttachments, err := s.reportAttachmentRepo.FindByReportAndDateRange(report.ReportId, startDate, endDate)
	if err != nil {
		// Non-fatal — log and fall through to regenerate
		log.Printf("Warning: Failed to check existing attachments for report %d, will regenerate: %v", report.ReportId, err)
	}

	var attachments []*models.ReportAttachment

	if len(existingAttachments) > 0 {
		allSent := true
		for _, att := range existingAttachments {
			if !att.IsEmailSent {
				allSent = false
				break
			}
		}

		if allSent {
			// Files exist and email already sent — just patch last_date_sent if it was missed
			log.Printf("Report %d already fully processed for %s to %s, updating last_date_sent only",
				report.ReportId, startDate, endDate)
			return s.updateLastDateSent(report, currentTime)
		}

		// Files exist but email not yet sent — check they're still on disk before reusing
		allFilesExist := true
		for _, att := range existingAttachments {
			if _, err := os.Stat(att.AttachmentPath); os.IsNotExist(err) {
				log.Printf("Warning: File missing for attachment %d (%s), will regenerate all",
					att.ReportAttachmentId, att.AttachmentPath)
				allFilesExist = false
				break
			}
		}

		if allFilesExist {
			log.Printf("Report %d has existing attachments for %s to %s but email not sent — retrying email only",
				report.ReportId, startDate, endDate)
			attachments = existingAttachments
		}
		// If files are missing, attachments stays nil and falls through to regenerate below
	}

	if attachments == nil {
		generateReq := &dto.GenerateReportRequest{
			ReportId:  report.ReportId,
			StartDate: startDate,
			EndDate:   endDate,
			Formats:   []string{"xlsx", "csv", "pdf"},
		}
		attachments, err = s.reportService.GenerateReport(generateReq)
		if err != nil {
			return fmt.Errorf("failed to generate report: %w", err)
		}
	}

	// Send email if configured
	if report.EmailTo != "" {
		err := s.sendReportEmail(report, attachments, startDate, endDate)
		if err != nil {
			log.Printf("Warning: Failed to send report email to %s: %v", report.EmailTo, err)
			// Don't return — email retry scheduler will pick it up
		} else {
			log.Printf("Successfully sent report email to %s", report.EmailTo)
			for _, attachment := range attachments {
				if err := s.markEmailAsSent(attachment.ReportAttachmentId); err != nil {
					log.Printf("Warning: Failed to mark email as sent for attachment %d: %v", attachment.ReportAttachmentId, err)
				}
			}
		}
	}

	if err := s.updateLastDateSent(report, currentTime); err != nil {
		log.Printf("Warning: Failed to update last_date_sent for report %d: %v", report.ReportId, err)
	}

	attachmentIDs := make([]string, 0, len(attachments))
	for _, att := range attachments {
		attachmentIDs = append(attachmentIDs, strconv.Itoa(int(att.ReportAttachmentId)))
	}
	log.Printf("Successfully processed report %d. Attachment IDs: %s", report.ReportId, strings.Join(attachmentIDs, ", "))

	return nil
}

// calculateDateRange calculates the appropriate date range for a report based on its frequency
func (s *ReportProcessingService) calculateDateRange(frequency string, currentTime time.Time) (string, string) {
	var startDate, endDate time.Time

	switch frequency {
	case "one_time":
		// For one-time reports, use a reasonable default range (last 30 days)
		// This can be customized based on your business needs
		endDate = currentTime.AddDate(0, 0, -1) // Yesterday
		startDate = endDate.AddDate(0, 0, -29)  // 30 days ago
		startDate = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location())
		endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, endDate.Location())

	case "daily":
		// Yesterday's data
		yesterday := currentTime.AddDate(0, 0, -1)
		startDate = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, yesterday.Location())
		endDate = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, yesterday.Location())

	case "weekly":
		// Previous week (Monday to Sunday)
		daysToSubtract := int(currentTime.Weekday())
		if daysToSubtract == 0 { // Sunday
			daysToSubtract = 7
		}
		lastSunday := currentTime.AddDate(0, 0, -daysToSubtract)
		startDate = lastSunday.AddDate(0, 0, -6) // Previous Monday
		startDate = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location())
		endDate = time.Date(lastSunday.Year(), lastSunday.Month(), lastSunday.Day(), 23, 59, 59, 0, lastSunday.Location())

	case "monthly":
		// Previous month
		lastMonth := currentTime.AddDate(0, -1, 0)
		startDate = time.Date(lastMonth.Year(), lastMonth.Month(), 1, 0, 0, 0, 0, lastMonth.Location())
		endDate = time.Date(lastMonth.Year(), lastMonth.Month()+1, 0, 23, 59, 59, 0, lastMonth.Location()) // Last day of month

	case "quarterly":
		// Previous quarter
		currentQuarter := s.getQuarter(currentTime)
		var prevQuarterStart time.Time
		if currentQuarter == 1 {
			// Previous quarter is Q4 of last year
			prevQuarterStart = time.Date(currentTime.Year()-1, 10, 1, 0, 0, 0, 0, currentTime.Location())
		} else {
			prevQuarterMonth := (currentQuarter-2)*3 + 1
			prevQuarterStart = time.Date(currentTime.Year(), time.Month(prevQuarterMonth), 1, 0, 0, 0, 0, currentTime.Location())
		}
		startDate = prevQuarterStart
		endDate = prevQuarterStart.AddDate(0, 3, 0).Add(-time.Second) // End of quarter

	case "annual":
		// Previous year
		lastYear := currentTime.AddDate(-1, 0, 0)
		startDate = time.Date(lastYear.Year(), 1, 1, 0, 0, 0, 0, lastYear.Location())
		endDate = time.Date(lastYear.Year(), 12, 31, 23, 59, 59, 0, lastYear.Location())
	}

	return startDate.Format(utils.DateOnlyFormat), endDate.Format(utils.DateOnlyFormat)
}

// updateLastDateSent updates the last_date_sent field for a report
func (s *ReportProcessingService) updateLastDateSent(report *models.Report, sentTime time.Time) error {
	// Format the time in Malaysia timezone
	sentTimeStr, err := utils.FormatToMalaysiaTime(sentTime, utils.FullDateTimeFormat)
	if err != nil {
		return fmt.Errorf("failed to format sent time: %w", err)
	}

	// Use optimized repository method for updating just the last_date_sent field
	return s.reportRepo.UpdateLastDateSent(report.ReportId, sentTimeStr)
}

// sendReportEmail sends an email with the report attachments (xlsx, csv, pdf)
func (s *ReportProcessingService) sendReportEmail(report *models.Report, attachments []*models.ReportAttachment, startDate, endDate string) error {
	// Build email attachments from all generated files
	emailAttachments := make([]email.Attachment, 0, len(attachments))

	for _, attachment := range attachments {
		fileBytes, err := os.ReadFile(attachment.AttachmentPath)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", attachment.AttachmentName, err)
		}

		emailAttachments = append(emailAttachments, email.Attachment{
			Name:    attachment.AttachmentName,
			Content: fileBytes,
			Type:    attachment.ContentType,
		})
	}

	// Use first attachment for email body reference (or just use report info)
	subject := s.generateEmailSubject(report, startDate, endDate)
	body := s.generateEmailBody(report, startDate, endDate, attachments)

	return s.emailService.SendEmailWithAttachments([]string{report.EmailTo}, subject, body, emailAttachments)
}

// generateEmailSubject creates an appropriate email subject for the report
func (s *ReportProcessingService) generateEmailSubject(report *models.Report, startDate, endDate string) string {
	switch report.Frequency {
	case "one_time":
		return fmt.Sprintf("Report: %s", report.Title)
	case "daily":
		return fmt.Sprintf("Daily Report: %s - %s", report.Title, startDate)
	case "weekly":
		return fmt.Sprintf("Weekly Report: %s - %s to %s", report.Title, startDate, endDate)
	case "monthly":
		return fmt.Sprintf("Monthly Report: %s - %s to %s", report.Title, startDate, endDate)
	case "quarterly":
		return fmt.Sprintf("Quarterly Report: %s - %s to %s", report.Title, startDate, endDate)
	case "annual":
		return fmt.Sprintf("Annual Report: %s - %s to %s", report.Title, startDate, endDate)
	default:
		return fmt.Sprintf("Report: %s - %s to %s", report.Title, startDate, endDate)
	}
}

// generateEmailBody creates an appropriate email body for the report
func (s *ReportProcessingService) generateEmailBody(report *models.Report, startDate, endDate string, attachments []*models.ReportAttachment) string {
	// Get current time in Malaysia timezone for the email
	currentTime, _ := utils.GetCurrentMalaysiaTime()
	sentTime := currentTime.Format("2006-01-02 15:04:05 MST")

	// Build attachment details rows for all formats
	attachmentRows := ""
	for _, attachment := range attachments {
		ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(attachment.AttachmentName), "."))
		fileSize := s.formatFileSize(attachment.AttachmentSize)
		attachmentRows += fmt.Sprintf(`
            <div class="info-row"><span class="label">%s:</span> <span class="value">%s (%s)</span></div>`,
			ext, attachment.AttachmentName, fileSize,
		)
	}

	// Create HTML email body
	return fmt.Sprintf(`
	<html>
	<head>
		<style>
			body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
			.container { max-width: 600px; margin: 0 auto; background-color: #f8f9fa; padding: 20px; border-radius: 5px; }
			.header { background-color: #d5c58a; color: black; padding: 15px; border-radius: 5px 5px 0 0; text-align: center; }
			.content { padding: 20px; background-color: white; border-radius: 0 0 5px 5px; }
			.info-box { background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin: 15px 0; }
			.info-row { margin: 8px 0; }
			.label { font-weight: bold; color: #495057; }
			.value { color: #6c757d; }
			.attachment-info { background-color: #e3f2fd; padding: 15px; border-radius: 5px; margin: 15px 0; border-left: 4px solid #2196f3; }
			.footer { margin-top: 20px; font-size: 12px; color: #666; text-align: center; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h2>📊 Automated Report Delivery</h2>
			</div>
			<div class="content">
				<p>Hello,</p>
				<p>Your scheduled <strong>%s</strong> report has been generated and is attached to this email.</p>
				
				<div class="info-box">
					<div class="info-row"><span class="label">Report Title:</span> <span class="value">%s</span></div>
					<div class="info-row"><span class="label">Frequency:</span> <span class="value">%s</span></div>
					<div class="info-row"><span class="label">Date Range:</span> <span class="value">%s to %s</span></div>
					<div class="info-row"><span class="label">Generated At:</span> <span class="value">%s</span></div>
				</div>

				<div class="attachment-info">
					<h4>📎 Attachment Details</h4>
					%s
				</div>
				<p>The attached files contain all the requested data and analytics for the specified period.</p>
			</div>
			<div class="footer">
				<p>This is an automated message from the Johor Ticketing System</p>
				<p>&copy; %d Johor Ticketing System. All rights reserved.</p>
			</div>
		</div>
	</body>
	</html>`,
		report.Frequency,
		report.Title,
		report.Frequency,
		startDate,
		endDate,
		sentTime,
		attachmentRows,
		currentTime.Year(),
	)
}

// formatFileSize converts bytes to a human-readable format
func (s *ReportProcessingService) formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// markEmailAsSent updates the is_email_sent status for a report attachment
func (s *ReportProcessingService) markEmailAsSent(attachmentId uint) error {
	// Update the attachment's email status
	attachment, err := s.reportAttachmentRepo.FindByID(attachmentId)
	if err != nil {
		return fmt.Errorf("failed to find attachment: %w", err)
	}
	if attachment == nil {
		return fmt.Errorf("attachment not found")
	}

	// Update the is_email_sent field to true
	attachment.IsEmailSent = true
	attachment.UpdatedAt = time.Now()

	return s.reportAttachmentRepo.Update(attachment)
}
