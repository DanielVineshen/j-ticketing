// File: j-ticketing/internal/core/handlers/post_analytics_handler.go
package handlers

import (
	dto "j-ticketing/internal/core/dto/post_analytics"
	service "j-ticketing/internal/core/services"
	"j-ticketing/pkg/errors"
	"j-ticketing/pkg/models"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type PostAnalyticsHandler struct {
	clickHouseService *service.ClickHouseService
}

func NewPostAnalyticsHandler(clickHouseService *service.ClickHouseService) *PostAnalyticsHandler {
	return &PostAnalyticsHandler{
		clickHouseService: clickHouseService,
	}
}

func (h *PostAnalyticsHandler) TrackEvent(c *fiber.Ctx) error {
	var req dto.PostAnalyticsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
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

	if err := h.clickHouseService.InsertEvent(
		req.Timestamp,
		req.Event,
		req.UserID,
		req.SessionID,
		req.DeviceType,
		req.Properties,
	); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to track event",
			"message": err.Error(),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(nil))
}
