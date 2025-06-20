// File: j-ticketing/internal/core/handlers/rail_menu_handler.go
package handlers

import (
	"fmt"

	dto "j-ticketing/internal/core/dto/rail_menu"
	services "j-ticketing/internal/core/services"
	"j-ticketing/pkg/models"
	"j-ticketing/pkg/utils"
	"j-ticketing/pkg/validation"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

// RailMenuHandler handles rail menu-related HTTP requests
type RailMenuHandler struct {
	railMenuService     *services.RailMenuService
	notificationService *services.NotificationService
}

// NewRailMenuHandler creates a new rail menu handler
func NewRailMenuHandler(railMenuService *services.RailMenuService, notificationService *services.NotificationService) *RailMenuHandler {
	return &RailMenuHandler{
		railMenuService:     railMenuService,
		notificationService: notificationService,
	}
}

// GetAdminRailMenusWithTicketGroups retrieves all rail menus with their associated ticket groups
func (h *RailMenuHandler) GetAdminRailMenusWithTicketGroups(c *fiber.Ctx) error {
	response, err := h.railMenuService.GetRailMenusWithTicketGroups("admin")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to retrieve rail menus: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// GetCustomerRailMenusWithTicketGroups retrieves all rail menus with their associated ticket groups
func (h *RailMenuHandler) GetCustomerRailMenusWithTicketGroups(c *fiber.Ctx) error {
	response, err := h.railMenuService.GetRailMenusWithTicketGroups("customer")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to retrieve rail menus: %v", err),
		})
	}

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// CreateRailMenu creates a new rail menu
func (h *RailMenuHandler) CreateRailMenu(c *fiber.Ctx) error {
	var req dto.CreateRailMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	response, err := h.railMenuService.CreateRailMenu(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to create rail menu: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)

	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Rail menu '%s' has been created", req.NameEn)
	// Create notification
	go func() {
		err := h.notificationService.CreateNotification(
			adminFullName,
			adminRole,
			"Rail Menu",
			"Create rail menu",
			message,
			malaysiaTime,
		)
		if err != nil {
			log.Error("Failed to create notification for create rail menu: ", err.Error())
		}
	}()

	return c.Status(fiber.StatusCreated).JSON(models.NewBaseSuccessResponse(response))
}

// UpdateRailMenu updates an existing rail menu's basic details
func (h *RailMenuHandler) UpdateRailMenu(c *fiber.Ctx) error {
	var req dto.UpdateRailMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	response, err := h.railMenuService.UpdateRailMenu(req.RailMenuId, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to update rail menu: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)

	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Rail menu '%s' has been updated", req.NameEn)
	// Create notification
	go func() {
		err := h.notificationService.CreateNotification(
			adminFullName,
			adminRole,
			"Rail Menu",
			"Update rail menu",
			message,
			malaysiaTime,
		)
		if err != nil {
			log.Error("Failed to create notification for update rail menu: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// DeleteRailMenu deletes a rail menu
func (h *RailMenuHandler) DeleteRailMenu(c *fiber.Ctx) error {
	var req dto.DeleteRailMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	response, railMenu, err := h.railMenuService.DeleteRailMenu(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to delete rail menu: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)

	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Rail menu '%s' has been deleted", railMenu.NameEn)
	// Create notification
	go func() {
		err := h.notificationService.CreateNotification(
			adminFullName,
			adminRole,
			"Rail Menu",
			"Delete rail menu",
			message,
			malaysiaTime,
		)
		if err != nil {
			log.Error("Failed to create notification for delete rail menu: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// UpdateAllPlacements updates the placement order of all rail menus
func (h *RailMenuHandler) UpdateAllPlacements(c *fiber.Ctx) error {
	var req dto.UpdatePlacementRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	response, err := h.railMenuService.UpdateAllPlacements(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to update rail menu placements: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)

	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Updated placements for %d rail menus", response.UpdatedCount)
	// Create notification
	go func() {
		err := h.notificationService.CreateNotification(
			adminFullName,
			adminRole,
			"Rail Menu",
			"Update rail menu placements",
			message,
			malaysiaTime,
		)
		if err != nil {
			log.Error("Failed to create notification for update rail menu placements: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// AssignTicketGroups assigns ticket groups to a rail menu
func (h *RailMenuHandler) AssignTicketGroups(c *fiber.Ctx) error {
	var req dto.AssignTicketGroupRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	response, err := h.railMenuService.AssignTicketGroups(req.RailMenuId, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to assign ticket groups: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)

	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Assigned %d ticket groups to rail menu", response.AssignedCount)
	// Create notification
	go func() {
		err := h.notificationService.CreateNotification(
			adminFullName,
			adminRole,
			"Rail Menu",
			"Assign ticket groups to rail menu",
			message,
			malaysiaTime,
		)
		if err != nil {
			log.Error("Failed to create notification for assign ticket groups to rail menu: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// RemoveTicketGroups removes ticket groups from a rail menu
func (h *RailMenuHandler) RemoveTicketGroups(c *fiber.Ctx) error {
	var req dto.RemoveTicketGroupRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := validation.ValidateStruct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	response, err := h.railMenuService.RemoveTicketGroups(req.RailMenuId, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to remove ticket groups: %v", err),
		})
	}

	adminFullName := c.Locals("fullName").(string)
	adminRole := c.Locals("role").(string)

	malaysiaTime, err := utils.FormatCurrentMalaysiaTime(utils.FullDateTimeFormat)
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Removed %d ticket groups from rail menu", response.RemovedCount)
	// Create notification
	go func() {
		err := h.notificationService.CreateNotification(
			adminFullName,
			adminRole,
			"Rail Menu",
			"Remove ticket groups from rail menu",
			message,
			malaysiaTime,
		)
		if err != nil {
			log.Error("Failed to create notification for remove ticket groups from rail menu: ", err.Error())
		}
	}()

	return c.JSON(models.NewBaseSuccessResponse(response))
}
