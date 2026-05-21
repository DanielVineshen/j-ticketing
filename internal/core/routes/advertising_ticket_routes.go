// File: j-ticketing/internal/core/routes/advertising_ticket_routes.go
package routes

import (
	"j-ticketing/internal/core/handlers"
	"j-ticketing/internal/core/middleware"
	"j-ticketing/pkg/jwt"

	"github.com/gofiber/fiber/v2"
)

// SetupAdvertisingTicketRoutes configures all advertising ticket routes
func SetupAdvertisingTicketRoutes(app *fiber.App, handler *handlers.AdvertisingTicketHandler, jwtService jwt.JWTService) {
	adTickets := app.Group("/api/advertisingTickets")

	// Admin CRUD
	adTickets.Get("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), handler.GetAll)
	adTickets.Post("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), handler.Create)
	adTickets.Put("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), handler.Update)
	adTickets.Delete("/", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), handler.Delete)

	// Rail menu assignment (admin)
	adTickets.Post("/railMenus", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), handler.AssignToRailMenu)
	adTickets.Delete("/railMenus", middleware.Protected(jwtService), middleware.HasAnyRole("ADMIN", "SYSADMIN", "MEMBER"), handler.RemoveFromRailMenu)
}
