// File: j-ticketing/internal/core/routes/visitor_analytics_routes.go
package routes

import (
	"j-ticketing/internal/core/handlers"
	"j-ticketing/internal/core/middleware"
	"j-ticketing/pkg/jwt"

	"github.com/gofiber/fiber/v2"
)

func SetupVisitorAnalyticsRoutes(app *fiber.App, visitorAnalyticsHandler *handlers.VisitorAnalyticsHandler, jwtService jwt.JWTService) {
	analytics := app.Group("/api/analytics")

	analytics.Get("/newVsReturningOnlineVisitors",
		middleware.Protected(jwtService),
		middleware.HasAnyRole("ADMIN", "MEMBER", "SYSADMIN"),
		visitorAnalyticsHandler.GetNewVsReturningVisitors)

	analytics.Get("/totalUniqueVisitors",
		middleware.Protected(jwtService),
		middleware.HasAnyRole("ADMIN", "MEMBER", "SYSADMIN"),
		visitorAnalyticsHandler.GetTotalUniqueVisitors)

	analytics.Get("/peakTimeAnalysis",
		middleware.Protected(jwtService),
		middleware.HasAnyRole("ADMIN", "MEMBER", "SYSADMIN"),
		visitorAnalyticsHandler.GetPeakTimeAnalysis)

	analytics.Get("/peakDayAnalysis",
		middleware.Protected(jwtService),
		middleware.HasAnyRole("ADMIN", "MEMBER", "SYSADMIN"),
		visitorAnalyticsHandler.GetPeakDayAnalysis)

	analytics.Get("/averageSessionDuration",
		middleware.Protected(jwtService),
		middleware.HasAnyRole("ADMIN", "MEMBER", "SYSADMIN"),
		visitorAnalyticsHandler.GetAverageSessionDuration)

	analytics.Get("/visitorsByDevice",
		middleware.Protected(jwtService),
		middleware.HasAnyRole("ADMIN", "MEMBER", "SYSADMIN"),
		visitorAnalyticsHandler.GetVisitorsByDevice)
}
