// File: j-ticketing/internal/core/routes/report_routes.go
package routes

import (
	"github.com/gofiber/fiber/v2"
	"j-ticketing/internal/core/handlers"
	"j-ticketing/internal/core/middleware"
	"j-ticketing/pkg/jwt"
)

// SetupReportRoutes configures all report related routes
func SetupReportRoutes(app *fiber.App, reportHandler *handlers.ReportHandler, jwtService jwt.JWTService) {
	// Report routes group
	reports := app.Group("/api")

	// Apply authentication and authorization middleware
	reports.Use(middleware.Protected(jwtService))
	reports.Use(middleware.HasAnyRole("ADMIN", "SYSADMIN"))

	// IMPORTANT: Specific routes MUST come before parameterized routes
	// Utility endpoints (specific routes first)
	reports.Get("/reports/data-options", reportHandler.GetValidDataOptions) // Get valid data options for report type

	// Attachment management (specific routes)
	reports.Get("/reports/attachments", reportHandler.GetAllReportAttachments)                       // Get all attachments for all reports
	reports.Delete("/report/attachment", reportHandler.DeleteReportAttachment)                       // Hard delete report attachment
	reports.Get("/report/attachment/:attachmentId/download", reportHandler.DownloadReportAttachment) // Download specific report attachment

	// CRUD operations (general routes)
	reports.Get("/report", reportHandler.GetReport)       // Get specific report by ID
	reports.Get("/reports", reportHandler.GetReports)     // List all reports (with optional filtering)
	reports.Post("report", reportHandler.CreateReport)    // Create new report configuration
	reports.Put("/report", reportHandler.UpdateReport)    // Update report configuration
	reports.Delete("/report", reportHandler.DeleteReport) // Soft delete report

	// Report generation and management (specific routes)
	reports.Post("/report/generate", reportHandler.GenerateReport) // Generate report file
	reports.Post("/report/preview", reportHandler.PreviewReport)   // Preview report data without saving

	// Parameterized routes (MUST come after specific routes)
	reports.Get("/reports/:id/attachments", reportHandler.GetReportAttachments) // Get all attachments for a report
}
