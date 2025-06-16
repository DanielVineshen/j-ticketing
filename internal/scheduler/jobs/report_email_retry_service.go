// File: j-ticketing/internal/scheduler/jobs/report_email_retry_service.go
package jobs

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	services "j-ticketing/internal/core/services"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/email"
	"j-ticketing/pkg/utils"
)

// ReportEmailRetryService handles retrying failed report emails
type ReportEmailRetryService struct {
	reportService           *services.ReportService
	reportRepo              repositories.ReportRepository
	reportAttachmentRepo    repositories.ReportAttachmentRepository
	emailService            email.EmailService
	reportProcessingService *ReportProcessingService
}

// NewReportEmailRetryService creates a new ReportEmailRetryService
func NewReportEmailRetryService(
	reportService *services.ReportService,
	reportRepo repositories.ReportRepository,
	reportAttachmentRepo repositories.ReportAttachmentRepository,
	emailService email.EmailService,
	reportProcessingService *ReportProcessingService,
) *ReportEmailRetryService {
	return &ReportEmailRetryService{
		reportService:           reportService,
		reportRepo:              reportRepo,
		reportAttachmentRepo:    reportAttachmentRepo,
		emailService:            emailService,
		reportProcessingService: reportProcessingService,
	}
}

// ProcessFailedEmailReports processes report attachments that haven't been emailed yet
func (s *ReportEmailRetryService) ProcessFailedEmailReports() (int, error) {
	log.Printf("Starting failed report email processing")

	// Get current time in Malaysia timezone
	currentTime, err := utils.GetCurrentMalaysiaTime()
	if err != nil {
		return 0, fmt.Errorf("failed to get current Malaysia time: %w", err)
	}

	// Find attachments that need email retry (created more than 5 minutes ago and not emailed)
	cutoffTime := currentTime.Add(-5 * time.Minute)
	attachments, err := s.reportAttachmentRepo.FindPendingEmails(cutoffTime)
	if err != nil {
		return 0, fmt.Errorf("failed to find pending email attachments: %w", err)
	}

	if len(attachments) == 0 {
		log.Printf("No failed report emails to retry")
		return 0, nil
	}

	log.Printf("Found %d report attachments with failed/pending emails", len(attachments))

	processedCount := 0
	for _, attachment := range attachments {
		err := s.retryReportEmail(&attachment)
		if err != nil {
			log.Printf("Failed to retry email for attachment %d: %v", attachment.ReportAttachmentId, err)
			continue
		}
		processedCount++
	}

	log.Printf("Successfully retried %d report emails", processedCount)
	return processedCount, nil
}

// retryReportEmail attempts to send the email for a report attachment
func (s *ReportEmailRetryService) retryReportEmail(attachment *models.ReportAttachment) error {
	log.Printf("Retrying email for attachment %d (%s)", attachment.ReportAttachmentId, attachment.AttachmentName)

	// Get the associated report
	report, err := s.reportRepo.FindByID(attachment.ReportId)
	if err != nil {
		return fmt.Errorf("failed to find report: %w", err)
	}
	if report == nil {
		return fmt.Errorf("report not found for attachment %d", attachment.ReportAttachmentId)
	}

	// Skip if report is deleted or has no email recipient
	if report.IsDeleted || report.EmailTo == "" {
		log.Printf("Skipping attachment %d - report deleted or no email recipient", attachment.ReportAttachmentId)
		return nil
	}

	// Check if file still exists
	if _, err := os.Stat(attachment.AttachmentPath); os.IsNotExist(err) {
		return fmt.Errorf("Excel file not found: %s", attachment.AttachmentPath)
	}

	// Extract date range from filename or use generic dates
	startDate, endDate := s.extractDateRangeFromFilename(attachment.AttachmentName)

	// Send the email
	err = s.reportProcessingService.sendReportEmail(report, attachment, startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	// Mark as sent
	err = s.markEmailAsSent(attachment)
	if err != nil {
		log.Printf("Warning: Failed to mark email as sent for attachment %d: %v", attachment.ReportAttachmentId, err)
		// Don't return error - email was sent successfully
	}

	log.Printf("Successfully retried email for attachment %d to %s", attachment.ReportAttachmentId, report.EmailTo)
	return nil
}

// markEmailAsSent updates the is_email_sent status for a report attachment
func (s *ReportEmailRetryService) markEmailAsSent(attachment *models.ReportAttachment) error {
	attachment.IsEmailSent = true
	attachment.UpdatedAt = time.Now()
	return s.reportAttachmentRepo.Update(attachment)
}

// extractDateRangeFromFilename attempts to extract date range from the filename
func (s *ReportEmailRetryService) extractDateRangeFromFilename(filename string) (string, string) {
	// The filename format is: "ReportTitle_20060102_150405_startDate_to_endDate_randomStr.xlsx"
	// We need to extract startDate and endDate from this pattern

	// Remove the .xlsx extension
	nameWithoutExt := strings.TrimSuffix(filename, ".xlsx")

	// Split by underscores
	parts := strings.Split(nameWithoutExt, "_")

	// We need to find the pattern: timestamp_startDate_to_endDate_randomStr
	// Work backwards from the end to find the pattern
	if len(parts) >= 5 {
		// Look for "to" keyword which separates start and end dates
		for i := len(parts) - 3; i >= 2; i-- {
			if parts[i] == "to" && i-1 >= 0 && i+1 < len(parts) {
				// Found "to" keyword, extract dates
				startDate := parts[i-1]
				endDate := parts[i+1]

				// Validate that these look like dates (YYYY-MM-DD format)
				if s.isValidDateFormat(startDate) && s.isValidDateFormat(endDate) {
					return startDate, endDate
				}
			}
		}
	}

	// Fallback: try to find dates by pattern matching (YYYY-MM-DD)
	for i, part := range parts {
		if s.isValidDateFormat(part) && i+2 < len(parts) && parts[i+1] == "to" && s.isValidDateFormat(parts[i+2]) {
			return part, parts[i+2]
		}
	}

	// If we can't extract dates from filename, use current date as fallback
	currentTime, _ := utils.GetCurrentMalaysiaTime()
	defaultDate := currentTime.Format(utils.DateOnlyFormat)

	log.Printf("Warning: Could not extract dates from filename '%s', using default date: %s", filename, defaultDate)
	return defaultDate, defaultDate
}

// isValidDateFormat checks if a string matches YYYY-MM-DD format
func (s *ReportEmailRetryService) isValidDateFormat(dateStr string) bool {
	// Check basic format: YYYY-MM-DD (10 characters with dashes in right places)
	if len(dateStr) != 10 || dateStr[4] != '-' || dateStr[7] != '-' {
		return false
	}

	// Try to parse it as a valid date
	_, err := time.Parse("2006-01-02", dateStr)
	return err == nil
}
