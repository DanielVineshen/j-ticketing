// File: j-ticketing/internal/core/handlers/rail_menu_handler.go
package handlers

import (
	"fmt"
	services "j-ticketing/internal/core/services"
	"time"

	dto "j-ticketing/internal/core/dto/rail_menu"
	"j-ticketing/pkg/models"
	"j-ticketing/pkg/validation"

	"github.com/gofiber/fiber/v2"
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
	adminFullName, ok := c.Locals("fullName").(string)
	if !ok {
		adminFullName = "Unknown Admin"
	}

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

	// Create notification
	go h.notificationService.CreateNotification(
		adminFullName,
		"ADMIN",
		"CREATE",
		"Rail Menu Created",
		fmt.Sprintf("Rail menu '%s' has been created", req.NameEn),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return c.Status(fiber.StatusCreated).JSON(models.NewBaseSuccessResponse(response))
}

// UpdateRailMenu updates an existing rail menu's basic details
func (h *RailMenuHandler) UpdateRailMenu(c *fiber.Ctx) error {
	adminFullName, ok := c.Locals("fullName").(string)
	if !ok {
		adminFullName = "Unknown Admin"
	}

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

	// Create notification
	go h.notificationService.CreateNotification(
		adminFullName,
		"ADMIN",
		"UPDATE",
		"Rail Menu Updated",
		fmt.Sprintf("Rail menu '%s' has been updated", req.NameEn),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// UpdateAllPlacements updates the placement order of all rail menus
func (h *RailMenuHandler) UpdateAllPlacements(c *fiber.Ctx) error {
	adminFullName, ok := c.Locals("fullName").(string)
	if !ok {
		adminFullName = "Unknown Admin"
	}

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

	// Create notification
	go h.notificationService.CreateNotification(
		adminFullName,
		"ADMIN",
		"UPDATE",
		"Rail Menu Placements Updated",
		fmt.Sprintf("Updated placements for %d rail menus", response.UpdatedCount),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// AssignTicketGroups assigns ticket groups to a rail menu
func (h *RailMenuHandler) AssignTicketGroups(c *fiber.Ctx) error {
	adminFullName, ok := c.Locals("fullName").(string)
	if !ok {
		adminFullName = "Unknown Admin"
	}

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

	// Create notification
	go h.notificationService.CreateNotification(
		adminFullName,
		"ADMIN",
		"ASSIGN",
		"Ticket Groups Assigned",
		fmt.Sprintf("Assigned %d ticket groups to rail menu", response.AssignedCount),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return c.JSON(models.NewBaseSuccessResponse(response))
}

// RemoveTicketGroups removes ticket groups from a rail menu
func (h *RailMenuHandler) RemoveTicketGroups(c *fiber.Ctx) error {
	adminFullName, ok := c.Locals("fullName").(string)
	if !ok {
		adminFullName = "Unknown Admin"
	}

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

	// Create notification
	go h.notificationService.CreateNotification(
		adminFullName,
		"ADMIN",
		"REMOVE",
		"Ticket Groups Removed",
		fmt.Sprintf("Removed %d ticket groups from rail menu", response.RemovedCount),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return c.JSON(models.NewBaseSuccessResponse(response))
}
