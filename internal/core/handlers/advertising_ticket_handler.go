// File: j-ticketing/internal/core/handlers/advertising_ticket_handler.go
package handlers

import (
	"fmt"

	dto "j-ticketing/internal/core/dto/advertising_ticket"
	services "j-ticketing/internal/core/services"
	"j-ticketing/pkg/models"
	"j-ticketing/pkg/utils"
	"j-ticketing/pkg/validation"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

// AdvertisingTicketHandler handles HTTP requests for advertising tickets
type AdvertisingTicketHandler struct {
	adTicketService     *services.AdvertisingTicketService
	notificationService *services.NotificationService
}

// NewAdvertisingTicketHandler creates a new AdvertisingTicketHandler
func NewAdvertisingTicketHandler(
	adTicketService *services.AdvertisingTicketService,
	notificationService *services.NotificationService,
) *AdvertisingTicketHandler {
	return &AdvertisingTicketHandler{
		adTicketService:     adTicketService,
		notificationService: notificationService,
	}
}

// GetAll returns all advertising tickets (admin view)
func (h *AdvertisingTicketHandler) GetAll(c *fiber.Ctx) error {
	response, err := h.adTicketService.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to retrieve advertising tickets: %v", err),
		})
	}
	return c.JSON(models.NewBaseSuccessResponse(response))
}

// Create creates a new advertising ticket
func (h *AdvertisingTicketHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateAdvertisingTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	response, err := h.adTicketService.Create(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to create advertising ticket: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)
	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	go func() {
		if err := h.notificationService.CreateNotification(
			adminFullName, adminRole, "Advertising Ticket", "Create advertising ticket",
			fmt.Sprintf("Advertising ticket '%s' has been created", req.TitleEn),
			malaysiaTime,
		); err != nil {
			log.Error("Failed to create notification for create advertising ticket: ", err.Error())
		}
	}()

	return c.Status(fiber.StatusCreated).JSON(models.NewBaseSuccessResponse(response))
}

// Update updates an existing advertising ticket
func (h *AdvertisingTicketHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateAdvertisingTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	response, err := h.adTicketService.Update(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to update advertising ticket: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)
	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	go func() {
		if err := h.notificationService.CreateNotification(
			adminFullName, adminRole, "Advertising Ticket", "Update advertising ticket",
			fmt.Sprintf("Advertising ticket '%s' has been updated", req.TitleEn),
			malaysiaTime,
		); err != nil {
			log.Error("Failed to create notification for update advertising ticket: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// Delete deletes an advertising ticket
func (h *AdvertisingTicketHandler) Delete(c *fiber.Ctx) error {
	var req dto.DeleteAdvertisingTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	response, ticket, err := h.adTicketService.Delete(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to delete advertising ticket: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)
	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	go func() {
		if err := h.notificationService.CreateNotification(
			adminFullName, adminRole, "Advertising Ticket", "Delete advertising ticket",
			fmt.Sprintf("Advertising ticket '%s' has been deleted", ticket.TitleEn),
			malaysiaTime,
		); err != nil {
			log.Error("Failed to create notification for delete advertising ticket: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// AssignToRailMenu links advertising tickets to a rail menu
func (h *AdvertisingTicketHandler) AssignToRailMenu(c *fiber.Ctx) error {
	var req dto.AssignAdvertisingTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	response, err := h.adTicketService.AssignToRailMenu(req.RailMenuId, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to assign advertising tickets: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)
	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	go func() {
		if err := h.notificationService.CreateNotification(
			adminFullName, adminRole, "Advertising Ticket", "Assign advertising tickets to rail menu",
			fmt.Sprintf("Assigned %d advertising tickets to rail menu", response.AssignedCount),
			malaysiaTime,
		); err != nil {
			log.Error("Failed to create notification for assign advertising tickets: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// RemoveFromRailMenu unlinks advertising tickets from a rail menu
func (h *AdvertisingTicketHandler) RemoveFromRailMenu(c *fiber.Ctx) error {
	var req dto.RemoveAdvertisingTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	response, err := h.adTicketService.RemoveFromRailMenu(req.RailMenuId, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to remove advertising tickets: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)
	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	go func() {
		if err := h.notificationService.CreateNotification(
			adminFullName, adminRole, "Advertising Ticket", "Remove advertising tickets from rail menu",
			fmt.Sprintf("Removed %d advertising tickets from rail menu", response.RemovedCount),
			malaysiaTime,
		); err != nil {
			log.Error("Failed to create notification for remove advertising tickets: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}
