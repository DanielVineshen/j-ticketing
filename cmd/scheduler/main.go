// File: j-ticketing/cmd/scheduler/main.go
package main

import (
	"fmt"
	service "j-ticketing/internal/core/services"
	"j-ticketing/internal/db"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/internal/scheduler/jobs"
	"j-ticketing/pkg/cache"
	"j-ticketing/pkg/config"
	"j-ticketing/pkg/email"
	"j-ticketing/pkg/middleware"
	"log"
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

	// Initialize repositories
	ticketGroupRepo := repositories.NewTicketGroupRepository(database)
	tagRepo := repositories.NewTagRepository(database)
	groupGalleryRepo := repositories.NewGroupGalleryRepository(database)
	ticketDetailRepo := repositories.NewTicketDetailRepository(database)
	orderTicketGroupRepo := repositories.NewOrderTicketGroupRepository(database)
	orderTicketInfoRepo := repositories.NewOrderTicketInfoRepository(database)
	orderTicketLogRepo := repositories.NewOrderTicketLogRepository(database)
	customerRepo := repositories.NewCustomerRepository(database)
	customerLogRepo := repositories.NewCustomerLogRepository(database)
	ticketVariantRepo := repositories.NewTicketVariantRepository(database)
	generalRepo := repositories.NewGeneralRepository(database)
	reportRepo := repositories.NewReportRepository(database)
	reportAttachmentRepo := repositories.NewReportAttachmentRepository(database)

	generalModel, _ := generalRepo.FindFirst()

	// Initialize email service
	emailService := email.NewEmailService(generalModel)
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
	orderTicketGroupService := service.NewOrderTicketGroupService(orderTicketGroupRepo, ticketGroupRepo)
	pdfService := service.NewPDFService()
	excelService := service.NewExcelService()
	reportService := service.NewReportService(
		reportRepo,
		reportAttachmentRepo,
		orderTicketGroupService,
		memberAnalyticsService,
		salesAnalyticsService,
		visitorAnalyticsService,
		excelService,
		emailService,
	)

	emailProcessingService := jobs.NewEmailProcessingService(paymentService, orderTicketGroupRepo, orderTicketInfoRepo, emailService, ticketGroupService, pdfService, orderService)

	reportProcessingService := jobs.NewReportProcessingService(
		reportService,
		reportRepo,
		reportAttachmentRepo,
		emailService,
	)

	reportEmailRetryService := jobs.NewReportEmailRetryService(
		reportService,
		reportRepo,
		reportAttachmentRepo,
		emailService,
		reportProcessingService,
	)

	initiateOrderService := jobs.NewInitiateOrderService(orderTicketGroupRepo, *customerService)

	pendingOrderService := jobs.NewPendingOrderService(orderTicketGroupRepo, *customerService)

	// Start schedulers based on environment variables
	if os.Getenv("DISABLE_TICKET_EMAIL_RETRY_SCHEDULER") != "true" {
		go runTicketEmailRetryScheduler(emailProcessingService)
	}

	if os.Getenv("DISABLE_REPORT_SCHEDULER") != "true" {
		go runReportScheduler(reportProcessingService)
	}

	if os.Getenv("DISABLE_REPORT_EMAIL_RETRY_SCHEDULER") != "true" {
		go runReportEmailRetryScheduler(reportEmailRetryService)
	}

	if os.Getenv("DISABLED_INITIATE_ORDER_CHECK_SCHEDULER") != "true" {
		go runInitiateOrderCheckScheduler(initiateOrderService)
	}

	if os.Getenv("DISABLED_PENDING_ORDER_CHECK_SCHEDULER") != "true" {
		go runPendingOrderCheckScheduler(pendingOrderService)
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.GlobalErrorHandler(slogger),
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New())

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.SchedulerPort)
	slogger.Info("Server starting",
		"address", addr,
		"version", "1.0.0")

	if err := app.Listen(addr); err != nil {
		slogger.Error("Error starting server", "error", err)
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

func runInitiateOrderCheckScheduler(initiateOrderService *jobs.InitiateOrderService) {
	log.Printf("INFO: Starting initiate order check scheduler")

	for {
		startTime := time.Now()
		log.Printf("INFO: Running scheduled task: Processing initiate orders")

		count, err := initiateOrderService.ProcessInitiateOrders()
		if err != nil {
			log.Printf("ERROR: Error processing initate orders: %v", err)
		} else {
			log.Printf("INFO: Initiate order processing complete (processed_count=%d)", count)
		}

		processingDuration := time.Since(startTime)
		nextRunAt := time.Now().Add(60 * time.Minute)

		log.Printf("INFO: Initiate order scheduler run complete, waiting 60 minutes until next run (processing_duration=%v, next_run_at=%v)",
			processingDuration, nextRunAt.Format(time.RFC3339))

		time.Sleep(60 * time.Minute)
	}
}

func runPendingOrderCheckScheduler(pendingOrderService *jobs.PendingOrderService) {
	log.Printf("INFO: Starting pending order check scheduler")

	for {
		startTime := time.Now()
		log.Printf("INFO: Running scheduled task: Processing pending orders")

		count, err := pendingOrderService.ProcessPendingOrders()
		if err != nil {
			log.Printf("ERROR: Error processing initate orders: %v", err)
		} else {
			log.Printf("INFO: Pending order processing complete (processed_count=%d)", count)
		}

		processingDuration := time.Since(startTime)
		nextRunAt := time.Now().Add(120 * time.Minute)

		log.Printf("INFO: Pending order scheduler run complete, waiting 120 minutes until next run (processing_duration=%v, next_run_at=%v)",
			processingDuration, nextRunAt.Format(time.RFC3339))

		time.Sleep(120 * time.Minute)
	}
}

// runEmailScheduler runs the email processing scheduler
func runTicketEmailRetryScheduler(emailService *jobs.EmailProcessingService) {
	log.Printf("INFO: Starting ticket email retry processing scheduler")

	for {
		startTime := time.Now()
		log.Printf("INFO: Running scheduled task: Processing email orders")

		count, err := emailService.ProcessPendingOrders()
		if err != nil {
			log.Printf("ERROR: Error processing failed email orders: %v", err)
		} else {
			log.Printf("INFO: Order email retry processing  (processed_count=%d)", count)
		}

		processingDuration := time.Since(startTime)
		nextRunAt := time.Now().Add(5 * time.Minute)

		log.Printf("INFO: Email order scheduler run complete, waiting 5 minutes until next run (processing_duration=%v, next_run_at=%v)",
			processingDuration, nextRunAt.Format(time.RFC3339))

		time.Sleep(5 * time.Minute)
	}
}

// runReportScheduler runs the report processing scheduler
func runReportScheduler(reportService *jobs.ReportProcessingService) {
	log.Printf("INFO: Starting report processing scheduler")

	for {
		startTime := time.Now()
		log.Printf("INFO: Running scheduled task: Processing reports")

		count, err := reportService.ProcessScheduledReports()
		if err != nil {
			log.Printf("ERROR: Error processing reports: %v", err)
		} else if count > 0 {
			log.Printf("INFO: Report processing complete (processed_count=%d)", count)
		}

		processingDuration := time.Since(startTime)
		// Run report scheduler every 30 minutes (less frequent than email processing)
		nextRunAt := time.Now().Add(30 * time.Minute)

		if count > 0 {
			log.Printf("INFO: Report scheduler run complete, waiting 30 minutes until next run (processing_duration=%v, next_run_at=%v)",
				processingDuration, nextRunAt.Format(time.RFC3339))
		}

		time.Sleep(30 * time.Minute)
	}
}

// runReportEmailRetryScheduler runs the report email retry scheduler
func runReportEmailRetryScheduler(retryService *jobs.ReportEmailRetryService) {
	log.Printf("INFO: Starting report email retry scheduler")

	for {
		startTime := time.Now()
		log.Printf("INFO: Running scheduled task: Retrying failed report emails")

		count, err := retryService.ProcessFailedEmailReports()
		if err != nil {
			log.Printf("ERROR: Error processing failed report emails: %v", err)
		} else if count > 0 {
			log.Printf("INFO: Report email retry processing complete (processed_count=%d)", count)
		}

		processingDuration := time.Since(startTime)
		// Run email retry scheduler every 10 minutes (more frequent than main report scheduler)
		nextRunAt := time.Now().Add(10 * time.Minute)

		if count > 0 {
			log.Printf("INFO: Report email retry scheduler run complete, waiting 10 minutes until next run (processing_duration=%v, next_run_at=%v)",
				processingDuration, nextRunAt.Format(time.RFC3339))
		}

		time.Sleep(10 * time.Minute)
	}
}
