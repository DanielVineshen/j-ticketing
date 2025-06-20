// File: j-ticketing/internal/core/routes/rail_menu_routes.go
package routes

import (
	"github.com/gofiber/fiber/v2"
	"j-ticketing/internal/core/handlers"
	"j-ticketing/internal/core/middleware"
	"j-ticketing/pkg/jwt"
)

// SetupRailMenuRoutes configures all rail menu related routes
func SetupRailMenuRoutes(app *fiber.App, railMenuHandler *handlers.RailMenuHandler, jwtService jwt.JWTService) {
	// Rail menu routes group
	railMenus := app.Group("/api/railMenus")

	// Public routes (no authentication required)
	railMenus.Get("/customer", railMenuHandler.GetCustomerRailMenusWithTicketGroups) // Get all rail menus with ticket groups

	// CRUD operations
	railMenus.Get("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.GetAdminRailMenusWithTicketGroups) // Get all rail menus with ticket groups
	railMenus.Post("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.CreateRailMenu)                   // Create new rail menu
	railMenus.Put("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.UpdateRailMenu)                    // Update rail menu basic details
	railMenus.Delete("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.DeleteRailMenu)                 // Delete rail menu
	railMenus.Put("/placements", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.UpdateAllPlacements)     // Update all rail menu placements

	// Ticket group assignment operations
	railMenus.Post("/ticketGroups", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.AssignTicketGroups)   // Assign ticket groups to rail menu
	railMenus.Delete("/ticketGroups", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), railMenuHandler.RemoveTicketGroups) // Remove ticket groups from rail menu
}
