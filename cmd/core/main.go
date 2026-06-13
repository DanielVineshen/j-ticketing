// File: j-ticketing/cmd/core/main.go
package main

import (
	"fmt"
	"j-ticketing/internal/core/handlers"
	"j-ticketing/internal/core/routes"
	service "j-ticketing/internal/core/services"
	"j-ticketing/internal/db"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/cache"
	"j-ticketing/pkg/config"
	"j-ticketing/pkg/email"
	"j-ticketing/pkg/jwt"
	"j-ticketing/pkg/middleware"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	// Initialize slogger first so we can use it throughout
	slogger := initLogger()

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		slogger.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Control auto-migration from environment variable
	autoMigrate := false
	if os.Getenv("AUTO_MIGRATE") == "true" {
		autoMigrate = true
		slogger.Info("Auto-migration is enabled")
	}

	createConstraints := false
	if os.Getenv("CREATE_CONSTRAINTS") == "true" {
		createConstraints = true
		slogger.Info("Create constraints is enabled")
	}

	// Initialize payment config
	//paymentConfig := payment.PaymentConfig{
	//	GatewayURL:      getRequiredEnv("PAYMENT_GATEWAY_URL", slogger),
	//	APIKey:          getRequiredEnv("JP_API_KEY", slogger),
	//	BaseURL:         getRequiredEnv("BASE_URL", slogger),
	//	AGToken:         getRequiredEnv("AG_TOKEN", slogger),
	//	FrontendBaseURL: getRequiredEnv("FRONTEND_BASE_URL", slogger),
	//}

	// Initialize database connection with auto-migration control
	dbConfig := &db.DBConfig{
		AutoMigrate:       autoMigrate,
		CreateConstraints: createConstraints,
		LogLevel:          gormLogger.Error,
	}

	database, err := db.GetDBConnection(cfg, dbConfig)
	if err != nil {
		slogger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	redisClient, err := cache.NewRedisClient(cfg)
	if err != nil {
		slog.Warn(fmt.Sprintf("Redis unavailable: %v", err))
		redisClient = nil
	}

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg)

	// Initialize repositories
	ticketGroupRepo := repositories.NewTicketGroupRepository(database)
	adminRepo := repositories.NewAdminRepository(database)
	customerRepo := repositories.NewCustomerRepository(database)
	tokenRepo := repositories.NewTokenRepository(database)
	tagRepo := repositories.NewTagRepository(database)
	groupGalleryRepo := repositories.NewGroupGalleryRepository(database)
	ticketDetailRepo := repositories.NewTicketDetailRepository(database)
	orderTicketGroupRepo := repositories.NewOrderTicketGroupRepository(database)
	orderTicketInfoRepo := repositories.NewOrderTicketInfoRepository(database)
	bannerRepo := repositories.NewBannerRepository(database)
	orderTicketLogRepo := repositories.NewOrderTicketLogRepository(database)
	customerLogRepo := repositories.NewCustomerLogRepository(database)
	notificationRepo := repositories.NewNotificationRepository(database)
	ticketVariantRepo := repositories.NewTicketVariantRepository(database)
	generalRepo := repositories.NewGeneralRepository(database)
	reportRepo := repositories.NewReportRepository(database)
	reportAttachmentRepo := repositories.NewReportAttachmentRepository(database)
	railMenuRepo := repositories.NewRailMenuRepository(database)
	railMenuTicketGroupRepo := repositories.NewRailMenuTicketGroupRepository(database)
	adTicketRepo := repositories.NewAdvertisingTicketRepository(database)
	railMenuAdTicketRepo := repositories.NewRailMenuAdvertisingTicketRepository(database)

	generalModel, _ := generalRepo.FindFirst()

	// Initialize email service
	emailService := email.NewEmailService(generalModel)

	// Initialize services
	paymentService := service.NewPaymentService(
		orderTicketGroupRepo,
		orderTicketInfoRepo,
		ticketGroupRepo,
		tagRepo,
		groupGalleryRepo,
		ticketDetailRepo,
		generalRepo,
	)
	ticketGroupService := service.NewTicketGroupService(
		ticketGroupRepo,
		tagRepo,
		groupGalleryRepo,
		ticketDetailRepo,
		ticketVariantRepo,
		generalRepo,
	)
	authService := service.NewAuthService(
		jwtService,
		adminRepo,
		customerRepo,
		tokenRepo,
		emailService,
		cfg.JWT.AccessTokenTTL,
		cfg.JWT.RefreshTokenTTL,
		cfg.Server.AuthAPIBaseUrl,
	)
	customerService := service.NewCustomerService(customerRepo, customerLogRepo, redisClient)
	orderService := service.NewOrderService(
		orderTicketGroupRepo,
		orderTicketInfoRepo,
		ticketGroupRepo,
		tagRepo,
		groupGalleryRepo,
		ticketDetailRepo,
		ticketGroupService,
		orderTicketLogRepo,
		generalRepo,
		customerService,
	)
	dashboardService := service.NewDashboardService(
		orderTicketGroupRepo,
		ticketGroupRepo,
		customerRepo,
		notificationRepo,
	)
	salesAnalyticsService := service.NewSalesAnalyticsService(
		orderTicketGroupRepo,
		ticketGroupRepo,
		customerRepo,
		ticketVariantRepo,
	)
	memberAnalyticsService := service.NewMemberAnalyticsService(
		customerRepo,
	)
	tempoBaseURL := os.Getenv("TEMPO_BASE_URL")
	if tempoBaseURL == "" {
		tempoBaseURL = "https://monitor.castis.io/api/datasources/proxy/uid/ceq48aagucqo0d"
	}
	tempoUsername := os.Getenv("TEMPO_USERNAME")
	tempoPassword := os.Getenv("TEMPO_PASSWORD")

	clickHouseService := service.NewClickHouseService(cfg)
	visitorAnalyticsService := service.NewVisitorAnalyticsService(
		tempoBaseURL,
		tempoUsername,
		tempoPassword,
		clickHouseService,
	)

	adminService := service.NewAdminServiceExtended(adminRepo, tokenRepo)
	tagService := service.NewTagService(tagRepo)
	bannerService := service.NewBannerService(bannerRepo)
	groupGalleryService := service.NewGroupGalleryService(groupGalleryRepo)
	pdfService := service.NewPDFService()
	notificationService := service.NewNotificationService(notificationRepo)
	generalService := service.NewGeneralService(generalRepo)
	orderTicketGroupService := service.NewOrderTicketGroupService(orderTicketGroupRepo, ticketGroupRepo)
	excelService := service.NewExcelService()
	reportService := service.NewReportService(reportRepo, reportAttachmentRepo, orderTicketGroupService, memberAnalyticsService, salesAnalyticsService, visitorAnalyticsService, excelService, emailService)
	railMenuService := service.NewRailMenuService(railMenuRepo, railMenuTicketGroupRepo, railMenuAdTicketRepo, ticketGroupRepo, tagRepo)
	adTicketService := service.NewAdvertisingTicketService(adTicketRepo, railMenuAdTicketRepo, railMenuRepo)

	// Initialize handlers
	memberAnalyticsHandler := handlers.NewMemberAnalyticsHandler(memberAnalyticsService)
	salesAnalyticsHandler := handlers.NewSalesAnalyticsHandler(salesAnalyticsService)
	visitorAnalyticsHandler := handlers.NewVisitorAnalyticsHandler(visitorAnalyticsService)
	adminHandler := handlers.NewAdminHandler(adminService, *notificationService)
	ticketGroupHandler := handlers.NewTicketGroupHandler(ticketGroupService, notificationService)
	authHandler := handlers.NewAuthHandler(authService, emailService, *customerService, *notificationService)
	customerHandler := handlers.NewCustomerHandler(*customerService, *notificationService)
	bannerHandler := handlers.NewBannerHandler(bannerService, *notificationService)
	groupGalleryHandler := handlers.NewGroupGalleryHandler(groupGalleryService)
	orderHandler := handlers.NewOrderHandler(orderService, *customerService, jwtService, paymentService, emailService, ticketGroupService, pdfService, *notificationService)
	paymentHandler := handlers.NewPaymentHandler(paymentService, emailService, ticketGroupService, pdfService, orderService, customerService, notificationService, generalRepo, cfg)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	pdfHandler := handlers.NewPDFHandler(pdfService)
	notificationHandler := handlers.NewNotificationHandler(*notificationService)
	tagHandler := handlers.NewTagHandler(tagService)
	generalHandler := handlers.NewGeneralHandler(generalService, *notificationService)
	onsiteVisitorsAnalyticsHandler := handlers.NewOnsiteVisitorsAnalyticsHandler(orderTicketGroupService, customerService)
	reportHandler := handlers.NewReportHandler(reportService)
	railMenuHandler := handlers.NewRailMenuHandler(railMenuService, notificationService)
	adTicketHandler := handlers.NewAdvertisingTicketHandler(adTicketService, notificationService)
	postAnalyticsHandler := handlers.NewPostAnalyticsHandler(clickHouseService)

	// Create Fiber app with adapted error handler for slog
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.GlobalErrorHandler(slogger),
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://admin.kcake.tv,https://etiket.kcake.tv,http://localhost:8080,http://localhost:13000,http://localhost:13001,http://139.59.253.119:3002,https://etiket.johor.gov.my,http://stagingetiket.johor.gov.my:3002,https://stg-ticketcms.castis.io,http://stagingetiket.johor.gov.my:3001,https://tiketadmin.johor.gov.my/",
		AllowMethods:     "GET,POST,PUT,DELETE",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))
	app.Static("/public", "./pkg/public")

	// Setup routes
	routes.SetupMemberAnalyticsRoutes(app, memberAnalyticsHandler, jwtService)
	routes.SetupSalesAnalyticsRoutes(app, salesAnalyticsHandler, jwtService)
	routes.SetupVisitorAnalyticsRoutes(app, visitorAnalyticsHandler, jwtService)
	routes.SetupAdminRoutes(app, adminHandler, jwtService)
	routes.SetupTicketGroupRoutes(app, ticketGroupHandler, jwtService)
	routes.SetupAuthRoutes(app, authHandler, jwtService)
	routes.SetupOrderRoutes(app, orderHandler, jwtService)
	routes.SetupPaymentRoutes(app, paymentHandler, generalRepo, ticketGroupRepo, orderTicketGroupRepo, cfg)
	routes.SetupViewRoutes(app)
	routes.SetupCustomerRoutes(app, customerHandler, jwtService)
	routes.SetupBannerRoutes(app, bannerHandler, jwtService)
	routes.SetupGroupGalleryRoutes(app, groupGalleryHandler)
	routes.SetupTicketPDFRoutes(app, pdfHandler)
	routes.SetupDashboardRoutes(app, dashboardHandler, jwtService)
	routes.SetupNotificationRoutes(app, notificationHandler, jwtService)
	routes.SetupTagRoutes(app, tagHandler, jwtService)
	routes.SetupGeneralRoutes(app, generalHandler, jwtService)
	routes.SetupOnsiteVisitorsAnalyticsRoutes(app, onsiteVisitorsAnalyticsHandler, jwtService)
	routes.SetupReportRoutes(app, reportHandler, jwtService)
	routes.SetupRailMenuRoutes(app, railMenuHandler, jwtService)
	routes.SetupHealthRoutes(app)
	routes.SetupAdvertisingTicketRoutes(app, adTicketHandler, jwtService)
	routes.SetupPostAnalyticsRoutes(app, postAnalyticsHandler)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.CorePort)
	slogger.Info("Server starting",
		"address", addr,
		"version", "1.0.0")

	if err := app.Listen(addr); err != nil {
		slogger.Error("Error starting server.", "error", err)
		os.Exit(1)
	}
}

// initLogger sets up an slog slogger with appropriate configuration
func initLogger() *slog.Logger {
	// Determine if we're in development mode
	isDev := os.Getenv("APP_ENV") != "production"

	var handler slog.Handler
	if isDev {
		// Development slogger: Text format with source location
		opts := &slog.HandlerOptions{
			Level:     slog.LevelDebug,
			AddSource: true,
		}
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		// Production slogger: JSON format
		opts := &slog.HandlerOptions{
			Level: slog.LevelInfo,
			// Custom time format similar to ISO8601
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					if t, ok := a.Value.Any().(time.Time); ok {
						a.Value = slog.StringValue(t.Format(time.RFC3339))
					}
				}
				return a
			},
		}
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	slogger := slog.New(handler)

	// Set as default slogger too (optional)
	slog.SetDefault(slogger)

	return slogger
}

// Helper function to get environment variables with required check
func getRequiredEnv(key string, slogger *slog.Logger) string {
	value := os.Getenv(key)
	if value == "" {
		slogger.Error("Required environment variable not set", "variable", key)
		os.Exit(1)
	}
	return value
}
