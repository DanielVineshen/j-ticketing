// File: j-ticketing/internal/core/handlers/onsite_visitors_analytics_handler.go
package handlers

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	service "j-ticketing/internal/core/services"
	"j-ticketing/pkg/models"
	"j-ticketing/pkg/utils"
	"time"
)

// OnsiteVisitorsAnalyticsHandler handles onsiteVisitorsAnalytics-related HTTP requests
type OnsiteVisitorsAnalyticsHandler struct {
	orderTicketGroupService *service.OrderTicketGroupService
	customerService         *service.CustomerService
}

// NewOnsiteVisitorsAnalyticsHandler creates a new onsiteVisitorsAnalytics handler
func NewOnsiteVisitorsAnalyticsHandler(orderTicketGroupService *service.OrderTicketGroupService, customerService *service.CustomerService) *OnsiteVisitorsAnalyticsHandler {
	return &OnsiteVisitorsAnalyticsHandler{
		orderTicketGroupService: orderTicketGroupService,
		customerService:         customerService,
	}
}

func (o *OnsiteVisitorsAnalyticsHandler) GetTotalOnsiteVisitors(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// Validate required parameters
	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "startDate and endDate are required parameters",
		})
	}

	// Validate date format
	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	response, err := o.orderTicketGroupService.GetTotalOnsiteVisitorsWithinRange(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to fetch records: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (o *OnsiteVisitorsAnalyticsHandler) GetNewVsReturningOnsiteVisitors(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// Validate required parameters
	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "startDate and endDate are required parameters",
		})
	}

	// Validate date format
	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	response, err := o.orderTicketGroupService.GetNewVsReturningOnsiteVisitors(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to fetch records: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (o *OnsiteVisitorsAnalyticsHandler) GetAveragePeakDayAnalysis(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// Validate required parameters
	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "startDate and endDate are required parameters",
		})
	}

	// Validate date format
	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	response, err := o.orderTicketGroupService.GetAveragePeakDayAnalysis(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to fetch records: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (o *OnsiteVisitorsAnalyticsHandler) GetVisitorsByAttraction(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// Validate required parameters
	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "startDate and endDate are required parameters",
		})
	}

	// Validate date format
	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	response, err := o.orderTicketGroupService.GetVisitorsByAttraction(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to fetch records: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (o *OnsiteVisitorsAnalyticsHandler) GetVisitorsByAgeGroup(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// Validate required parameters
	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "startDate and endDate are required parameters",
		})
	}

	// Validate date format
	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	response, err := o.orderTicketGroupService.GetVisitorsByAgeGroup(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to fetch records: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (o *OnsiteVisitorsAnalyticsHandler) GetVisitorsByNationality(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// Validate required parameters
	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "startDate and endDate are required parameters",
		})
	}

	// Validate date format
	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	response, err := o.orderTicketGroupService.GetVisitorsByNationality(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to fetch records: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// Helper function to validate date format
func isValidDateFormat(dateStr string) bool {
	_, err := time.Parse(utils.DateOnlyFormat, dateStr)
	return err == nil
}
