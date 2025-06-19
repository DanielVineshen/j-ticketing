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

	// IMPORTANT: Specific routes MUST come before parameterized routes
	// Utility endpoints (specific routes first)
	reports.Get("/reports/data-options", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.GetValidDataOptions) // Get valid data options for report type

	// Attachment management (specific routes)
	reports.Get("/reports/attachments", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.GetAllReportAttachments)                       // Get all attachments for all reports
	reports.Delete("/report/attachment", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.DeleteReportAttachment)                       // Hard delete report attachment
	reports.Get("/report/attachment/:attachmentId/download", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.DownloadReportAttachment) // Download specific report attachment

	// CRUD operations (general routes)
	reports.Get("/report", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.GetReport)       // Get specific report by ID
	reports.Get("/reports", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.GetReports)     // List all reports (with optional filtering)
	reports.Post("report", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.CreateReport)    // Create new report configuration
	reports.Put("/report", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.UpdateReport)    // Update report configuration
	reports.Delete("/report", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.DeleteReport) // Soft delete report

	// Report generation and management (specific routes)
	reports.Post("/report/generate", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.GenerateReport) // Generate report file
	reports.Post("/report/preview", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.PreviewReport)   // Preview report data without saving

	// Parameterized routes (MUST come after specific routes)
	reports.Get("/reports/:id/attachments", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN"), reportHandler.GetReportAttachments) // Get all attachments for a report
}
