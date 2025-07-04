package handlers

import (
	dto "j-ticketing/internal/core/dto/visitor_analytics"
	service "j-ticketing/internal/core/services"
	"j-ticketing/pkg/errors"
	"j-ticketing/pkg/models"
	"j-ticketing/pkg/utils"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

type VisitorAnalyticsHandler struct {
	visitorAnalyticsService *service.VisitorAnalyticsService
}

func NewVisitorAnalyticsHandler(visitorAnalyticsService *service.VisitorAnalyticsService) *VisitorAnalyticsHandler {
	return &VisitorAnalyticsHandler{
		visitorAnalyticsService: visitorAnalyticsService,
	}
}

// validateDateRange validates that the date range meets infrastructure requirements
func (h *VisitorAnalyticsHandler) validateDateRange(startDate, endDate string) error {
	// Load Malaysia timezone
	malaysiaLocation, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		malaysiaLocation = time.UTC // fallback to UTC if timezone loading fails
	}

	// Get current time in Malaysia timezone
	now := time.Now().In(malaysiaLocation)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, malaysiaLocation)

	// Parse the provided dates
	start, err := time.ParseInLocation(utils.DateOnlyFormat, startDate, malaysiaLocation)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "Invalid start date format. Expected YYYY-MM-DD")
	}

	end, err := time.ParseInLocation(utils.DateOnlyFormat, endDate, malaysiaLocation)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, "Invalid end date format. Expected YYYY-MM-DD")
	}

	// Validation 1: End date cannot be in the future
	if end.After(today) {
		return fiber.NewError(http.StatusBadRequest, "End date cannot be in the future. Maximum end date is today")
	}

	// Validation 2: Start date cannot be more than 6 days ago from today (7 days total including today)
	sixDaysAgo := today.AddDate(0, 0, -6)
	if start.Before(sixDaysAgo) {
		return fiber.NewError(http.StatusBadRequest, "Start date cannot be more than 7 days ago. Earliest allowed start date is "+sixDaysAgo.Format(utils.DateOnlyFormat))
	}

	// Validation 3: Start date must be before or equal to end date
	if start.After(end) {
		return fiber.NewError(http.StatusBadRequest, "Start date must be before or equal to end date")
	}

	// Validation 4: Date range cannot exceed 7 days
	if end.Sub(start) > 7*24*time.Hour {
		return fiber.NewError(http.StatusBadRequest, "Date range cannot exceed 7 days")
	}

	return nil
}

func (h *VisitorAnalyticsHandler) GetNewVsReturningVisitors(c *fiber.Ctx) error {
	var req dto.VisitorAnalyticsRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request parameters",
			"message": err.Error(),
		})
	}

	if err := req.Validate(); err != nil {
		if validationErr, ok := err.(*errors.ValidationError); ok {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": validationErr.FieldErrors,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Additional date range validation
	if err := h.validateDateRange(req.StartDate, req.EndDate); err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":   "Date range validation failed",
				"message": fiberErr.Message,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Date range validation failed",
			"message": err.Error(),
		})
	}

	response, err := h.visitorAnalyticsService.GetNewVsReturningVisitors(req.StartDate, req.EndDate)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve new vs returning visitors",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (h *VisitorAnalyticsHandler) GetTotalUniqueVisitors(c *fiber.Ctx) error {
	var req dto.VisitorAnalyticsRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request parameters",
			"message": err.Error(),
		})
	}

	if err := req.Validate(); err != nil {
		if validationErr, ok := err.(*errors.ValidationError); ok {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": validationErr.FieldErrors,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Additional date range validation
	if err := h.validateDateRange(req.StartDate, req.EndDate); err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":   "Date range validation failed",
				"message": fiberErr.Message,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Date range validation failed",
			"message": err.Error(),
		})
	}

	response, err := h.visitorAnalyticsService.GetTotalUniqueVisitors(req.StartDate, req.EndDate)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve total unique visitors",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (h *VisitorAnalyticsHandler) GetPeakTimeAnalysis(c *fiber.Ctx) error {
	var req dto.VisitorAnalyticsRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request parameters",
			"message": err.Error(),
		})
	}

	if err := req.Validate(); err != nil {
		if validationErr, ok := err.(*errors.ValidationError); ok {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": validationErr.FieldErrors,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Additional date range validation
	if err := h.validateDateRange(req.StartDate, req.EndDate); err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":   "Date range validation failed",
				"message": fiberErr.Message,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Date range validation failed",
			"message": err.Error(),
		})
	}

	response, err := h.visitorAnalyticsService.GetPeakTimeAnalysis(req.StartDate, req.EndDate)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve peak time analysis",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (h *VisitorAnalyticsHandler) GetPeakDayAnalysis(c *fiber.Ctx) error {
	var req dto.VisitorAnalyticsRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request parameters",
			"message": err.Error(),
		})
	}

	if err := req.Validate(); err != nil {
		if validationErr, ok := err.(*errors.ValidationError); ok {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": validationErr.FieldErrors,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Additional date range validation
	if err := h.validateDateRange(req.StartDate, req.EndDate); err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":   "Date range validation failed",
				"message": fiberErr.Message,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Date range validation failed",
			"message": err.Error(),
		})
	}

	response, err := h.visitorAnalyticsService.GetPeakDayAnalysis(req.StartDate, req.EndDate)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve peak day analysis",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (h *VisitorAnalyticsHandler) GetAverageSessionDuration(c *fiber.Ctx) error {
	var req dto.VisitorAnalyticsRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request parameters",
			"message": err.Error(),
		})
	}

	if err := req.Validate(); err != nil {
		if validationErr, ok := err.(*errors.ValidationError); ok {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": validationErr.FieldErrors,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Additional date range validation
	if err := h.validateDateRange(req.StartDate, req.EndDate); err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":   "Date range validation failed",
				"message": fiberErr.Message,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Date range validation failed",
			"message": err.Error(),
		})
	}

	response, err := h.visitorAnalyticsService.GetAverageSessionDuration(req.StartDate, req.EndDate)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve average session duration",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

func (h *VisitorAnalyticsHandler) GetVisitorsByDevice(c *fiber.Ctx) error {
	var req dto.VisitorAnalyticsRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request parameters",
			"message": err.Error(),
		})
	}

	if err := req.Validate(); err != nil {
		if validationErr, ok := err.(*errors.ValidationError); ok {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": validationErr.FieldErrors,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"message": err.Error(),
		})
	}

	// Additional date range validation
	if err := h.validateDateRange(req.StartDate, req.EndDate); err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":   "Date range validation failed",
				"message": fiberErr.Message,
			})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Date range validation failed",
			"message": err.Error(),
		})
	}

	response, err := h.visitorAnalyticsService.GetVisitorsByDevice(req.StartDate, req.EndDate)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve visitors by device",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}
