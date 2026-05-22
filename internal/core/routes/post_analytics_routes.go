// File: j-ticketing/internal/core/routes/post_analytics_routes.go
package routes

import (
	"j-ticketing/internal/core/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupPostAnalyticsRoutes(app *fiber.App, postAnalyticsHandler *handlers.PostAnalyticsHandler) {
	analytics := app.Group("/api/analytics")

	analytics.Post("/track", postAnalyticsHandler.TrackEvent)
}
