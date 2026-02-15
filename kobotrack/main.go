package main

import (
	"KoboTC/internal/config"
	"KoboTC/internal/database"
	"KoboTC/internal/export"
	"KoboTC/internal/handler"
	"KoboTC/internal/jobs"
	"KoboTC/internal/logging"
	appmetrics "KoboTC/internal/metrics"
	"KoboTC/internal/middleware"
	"KoboTC/internal/repository"
	"KoboTC/internal/sentryutil"
	"KoboTC/internal/service"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"go.uber.org/zap"
)

func main() {
	// Initialize structured logger
	logging.InitLogger()
	cfg := config.Load()

	// Initialize Sentry (no-op if SENTRY_DSN is empty)
	if err := sentryutil.Init(cfg.SentryDSN, "production"); err != nil {
		logging.Logger.Warn("Sentry init failed", zap.Error(err))
	}
	defer sentryutil.Flush()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	logging.Logger.Info("Database connected successfully")

	// Initialize repositories
	schoolRepo := repository.NewSchoolRepository(db)
	studentRepo := repository.NewStudentRepository(db)
	chargeRepo := repository.NewChargeRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	ledgerRepo := repository.NewLedgerRepository(db)
	allocationRepo := repository.NewAllocationRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	parentSessionRepo := repository.NewParentSessionRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	webhookEventRepo := repository.NewWebhookEventRepository(db)

	// Initialize services
	studentService := service.NewStudentService(studentRepo, ledgerRepo)
	chargeService := service.NewChargeService(chargeRepo, ledgerRepo, studentRepo)
	paymentService := service.NewPaymentService(paymentRepo)
	smsService := service.NewSMSService(cfg)

	// ReconciliationService now receives db directly so it can open
	// serializable transactions for atomic allocate / unallocate.
	reconciliationService := service.NewReconciliationService(
		paymentRepo, chargeRepo, allocationRepo, ledgerRepo, studentRepo,
		smsService, db,
	)

	whatsappService := service.NewWhatsAppService(cfg, studentRepo, ledgerRepo)
	pdfService := service.NewPDFService()
	paymentGatewayService := service.NewPaymentGatewayService(cfg)
	importService := service.NewImportService(paymentRepo)
	dashboardService := service.NewDashboardService(chargeRepo, paymentRepo, ledgerRepo, studentRepo)
	schoolService := service.NewSchoolService(schoolRepo)
	bulkService := service.NewBulkService(studentService, chargeService)
	authService := service.NewAuthService(userRepo, sessionRepo, auditRepo)
	parentAuthService := service.NewParentAuthService(studentRepo, parentSessionRepo, schoolRepo)
	rateLimiter := middleware.NewRateLimiter()

	// Reports service + exporter
	reportService := service.NewReportService(db, paymentRepo, chargeRepo, studentRepo, allocationRepo)
	exporter := export.NewExcelExporter()
	reportHandler := handler.NewReportHandler(reportService, exporter)

	// Initialize handlers
	h := handler.NewHandler(
		studentService,
		chargeService,
		paymentService,
		reconciliationService,
		smsService,
		whatsappService,
		pdfService,
		importService,
		dashboardService,
		allocationRepo,
		bulkService,
		schoolService,
		auditRepo,
		webhookEventRepo,
		cfg.HubtelWebhookSecret,
	)

	authHandler := handler.NewAuthHandler(authService, schoolRepo, rateLimiter, auditRepo, sessionRepo)
	parentHandler := handler.NewParentHandler(parentAuthService, studentService, allocationRepo, ledgerRepo, whatsappService, paymentGatewayService, pdfService, paymentService, chargeService)

	r := mux.NewRouter()

	// Public routes (no authentication required)
	r.HandleFunc("/health", h.HealthCheck).Methods("GET")
	r.HandleFunc("/metrics", appmetrics.Handler).Methods("GET")
	// Login with rate limit middleware - blocks IPs after 5 failed attempts in 15 min
	r.Handle("/api/auth/login", middleware.LoginRateLimitMiddleware(rateLimiter)(http.HandlerFunc(authHandler.Login))).Methods("POST")
	// Portal login (parent/customer)
	r.HandleFunc("/api/parent/login", parentHandler.Login).Methods("POST")
	r.HandleFunc("/api/parent/context", parentHandler.PortalContext).Methods("GET")
	// Aliases for neutral naming
	r.HandleFunc("/api/portal/login", parentHandler.Login).Methods("POST")
	r.HandleFunc("/api/portal/context", parentHandler.PortalContext).Methods("GET")

	// Protected routes (require authentication)
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware(authService))

	// Report endpoints (authenticated, role-based access)
	reportsAPI := api.PathPrefix("/reports").Subrouter()
	reportsAPI.Use(middleware.RequireRole("system_admin", "admin", "accountant", "viewer"))

	// Report generation
	reportsAPI.HandleFunc("/payments", reportHandler.GetPaymentSummary).Methods("GET")
	reportsAPI.HandleFunc("/outstanding-balances", reportHandler.GetOutstandingBalances).Methods("GET")
	reportsAPI.HandleFunc("/collection-rate", reportHandler.GetCollectionRate).Methods("GET")
	reportsAPI.HandleFunc("/reconciliation-summary", reportHandler.GetReconciliationSummary).Methods("GET")
	reportsAPI.HandleFunc("/collection-monthly", reportHandler.GetMonthlyCollection).Methods("GET")
	reportsAPI.HandleFunc("/payment-trends", reportHandler.GetPaymentTrends).Methods("GET")

	// Export endpoints
	reportsAPI.HandleFunc("/export/payments", reportHandler.ExportPaymentSummaryExcel).Methods("GET")
	reportsAPI.HandleFunc("/export/outstanding-balances", reportHandler.ExportOutstandingBalancesExcel).Methods("GET")
	reportsAPI.HandleFunc("/export/collection-rate", reportHandler.ExportCollectionRateExcel).Methods("GET")
	reportsAPI.HandleFunc("/export/reconciliation-summary", reportHandler.ExportReconciliationSummaryExcel).Methods("GET")
	reportsAPI.HandleFunc("/export/collection-monthly", reportHandler.ExportMonthlyCollectionExcel).Methods("GET")
	reportsAPI.HandleFunc("/export/payment-trends", reportHandler.ExportPaymentTrendsExcel).Methods("GET")

	// Auth routes
	api.HandleFunc("/auth/me", authHandler.GetCurrentUser).Methods("GET")
	api.HandleFunc("/auth/logout", authHandler.Logout).Methods("POST")
	api.HandleFunc("/auth/change-password", authHandler.ChangePassword).Methods("POST")

	// Parent portal routes (parent token)
	parentAPI := r.PathPrefix("/api/parent").Subrouter()
	parentAPI.Use(middleware.ParentAuthMiddleware(parentAuthService))
	parentAPI.HandleFunc("/me", parentHandler.Me).Methods("GET")
	parentAPI.HandleFunc("/payments", parentHandler.Payments).Methods("GET")
	parentAPI.HandleFunc("/receipts", parentHandler.Receipts).Methods("GET")
	parentAPI.HandleFunc("/receipts/{id}", parentHandler.ReceiptByID).Methods("GET")
	parentAPI.HandleFunc("/request-statement", parentHandler.RequestStatement).Methods("POST")
	parentAPI.HandleFunc("/initiate-payment", parentHandler.InitiatePayment).Methods("POST")
	parentAPI.HandleFunc("/statement-pdf", parentHandler.StatementPDF).Methods("GET")
	parentAPI.HandleFunc("/statement-pdf-all", parentHandler.StatementPDFAll).Methods("GET")
	parentAPI.HandleFunc("/logout", parentHandler.Logout).Methods("POST")

	// Portal alias routes (same handlers, neutral naming)
	portalAPI := r.PathPrefix("/api/portal").Subrouter()
	portalAPI.Use(middleware.ParentAuthMiddleware(parentAuthService))
	portalAPI.HandleFunc("/me", parentHandler.Me).Methods("GET")
	portalAPI.HandleFunc("/payments", parentHandler.Payments).Methods("GET")
	portalAPI.HandleFunc("/receipts", parentHandler.Receipts).Methods("GET")
	portalAPI.HandleFunc("/receipts/{id}", parentHandler.ReceiptByID).Methods("GET")
	portalAPI.HandleFunc("/request-statement", parentHandler.RequestStatement).Methods("POST")
	portalAPI.HandleFunc("/initiate-payment", parentHandler.InitiatePayment).Methods("POST")
	portalAPI.HandleFunc("/statement-pdf", parentHandler.StatementPDF).Methods("GET")
	portalAPI.HandleFunc("/statement-pdf-all", parentHandler.StatementPDFAll).Methods("GET")
	portalAPI.HandleFunc("/logout", parentHandler.Logout).Methods("POST")

	// Schools (authenticated users can list; only platform admin can create)
	api.HandleFunc("/schools", h.ListSchools).Methods("GET")
	adminAPI := r.PathPrefix("/api/admin").Subrouter()
	adminAPI.Use(middleware.AuthMiddleware(authService))

	tenantAdminAPI := adminAPI.PathPrefix("").Subrouter()
	tenantAdminAPI.Use(middleware.RequireRole("system_admin", "admin"))
	tenantAdminAPI.HandleFunc("/users", authHandler.ListUsers).Methods("GET")
	tenantAdminAPI.HandleFunc("/users", authHandler.CreateUser).Methods("POST")

	platformAdminAPI := adminAPI.PathPrefix("").Subrouter()
	platformAdminAPI.Use(middleware.RequireRole("system_admin"))
	platformAdminAPI.HandleFunc("/schools", h.CreateSchool).Methods("POST")
	platformAdminAPI.HandleFunc("/schools/{id}", h.UpdateSchool).Methods("PUT")
	platformAdminAPI.HandleFunc("/audit", authHandler.GetAuditLogs).Methods("GET")
	platformAdminAPI.HandleFunc("/blocked-ips", authHandler.GetBlockedIPs).Methods("GET")
	platformAdminAPI.HandleFunc("/blocked-ips/unblock", authHandler.UnblockIP).Methods("POST")

	tenantAdminAPI.HandleFunc("/users/{id}", authHandler.UpdateUser).Methods("PUT")

	// Dashboard
	api.HandleFunc("/dashboard", h.GetDashboard).Methods("GET")

	// Students (all authenticated users can view, only admin/accountant/platform_admin can modify)
	api.HandleFunc("/students", h.ListStudents).Methods("GET")
	api.HandleFunc("/students/{id}", h.GetStudent).Methods("GET")

	studentsWrite := api.PathPrefix("/students").Subrouter()
	studentsWrite.Use(middleware.RequireRole("system_admin", "admin", "accountant"))
	studentsWrite.HandleFunc("", h.CreateStudent).Methods("POST")
	studentsWrite.HandleFunc("/{id}", h.UpdateStudent).Methods("PUT")
	studentsWrite.HandleFunc("/bulk", h.BulkCreateStudents).Methods("POST")

	studentsDelete := api.PathPrefix("/students").Subrouter()
	studentsDelete.Use(middleware.RequireRole("system_admin", "admin"))
	studentsDelete.HandleFunc("/{id}", h.DeleteStudent).Methods("DELETE")

	// Charges (all can view, only admin/accountant/platform_admin can create)
	api.HandleFunc("/charges", h.ListCharges).Methods("GET")
	api.HandleFunc("/charges/{id}", h.GetCharge).Methods("GET")

	chargesWrite := api.PathPrefix("/charges").Subrouter()
	chargesWrite.Use(middleware.RequireRole("system_admin", "admin", "accountant"))
	chargesWrite.HandleFunc("", h.CreateCharge).Methods("POST")
	chargesWrite.HandleFunc("/bulk", h.BulkCreateCharges).Methods("POST")

	// Payments (all can view)
	api.HandleFunc("/payments", h.ListPayments).Methods("GET")
	api.HandleFunc("/payments/{id}", h.GetPayment).Methods("GET")
	api.HandleFunc("/payments/import", h.ImportPayments).Methods("POST")

	// Reconciliation (only admin/accountant/platform_admin can allocate)
	api.HandleFunc("/reconciliation/matches/{paymentId}", h.GetMatches).Methods("GET")

	reconWrite := api.PathPrefix("/reconciliation").Subrouter()
	reconWrite.Use(middleware.RequireRole("system_admin", "admin", "accountant"))
	reconWrite.HandleFunc("/allocate", h.AllocatePayment).Methods("POST")
	reconWrite.HandleFunc("/allocate-batch", h.AllocatePaymentBatch).Methods("POST")
	reconWrite.HandleFunc("/auto-allocate", h.AutoAllocatePayments).Methods("POST")

	reconDelete := api.PathPrefix("/reconciliation").Subrouter()
	reconDelete.Use(middleware.RequireRole("system_admin", "admin"))
	reconDelete.HandleFunc("/unallocate", h.UnallocatePayment).Methods("POST")

	// Allocations
	api.HandleFunc("/allocations/payment/{paymentId}", h.GetAllocationsByPayment).Methods("GET")
	api.HandleFunc("/allocations/charge/{chargeId}", h.GetAllocationsByCharge).Methods("GET")

	// Receipts
	api.HandleFunc("/receipts/{allocationId}", h.GenerateReceipt).Methods("GET")

	// Bulk operations (admin/accountant/platform_admin only)
	bulkAPI := api.PathPrefix("/bulk").Subrouter()
	bulkAPI.Use(middleware.RequireRole("system_admin", "admin", "accountant"))
	bulkAPI.HandleFunc("/students/import", h.BulkImportStudents).Methods("POST")
	bulkAPI.HandleFunc("/students/validate", h.ValidateStudentCSV).Methods("POST")
	bulkAPI.HandleFunc("/charges/import", h.BulkImportCharges).Methods("POST")
	bulkAPI.HandleFunc("/charges/class", h.BulkCreateChargesForClass).Methods("POST")

	// WhatsApp webhook (public — Twilio POSTs here)
	r.HandleFunc("/api/whatsapp/webhook", h.WhatsAppWebhook).Methods("POST")
	// Hubtel payment webhook (public — Hubtel POSTs here when parent completes MoMo payment)
	r.HandleFunc("/api/webhooks/hubtel-payment", h.HubtelPaymentWebhook).Methods("POST")

	// Test endpoint to trigger a panic (useful for verifying Sentry integration)
	r.HandleFunc("/test-sentry", func(w http.ResponseWriter, r *http.Request) {
		panic("intentional test panic for Sentry")
	}).Methods("GET")

	r.Use(loggingMiddleware)
	r.Use(middleware.RecoveryMiddleware)

	// Session tracker middleware updates last_activity on each request
	r.Use(middleware.SessionTrackerMiddleware(sessionRepo))

	// Start background session cleanup job
	stopCh := make(chan struct{})
	jobs.StartSessionCleanup(
		sessionRepo,
		time.Duration(cfg.SessionCleanupIntervalMinutes)*time.Minute,
		time.Duration(cfg.SessionInactivityMinutes)*time.Minute,
		stopCh,
	)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{cfg.CORSOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	finalHandler := corsHandler.Handler(r)

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      finalHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logging.Logger.Info("Server starting", zap.String("port", cfg.ServerPort))
	logging.Logger.Info("Default login credentials:")
	logging.Logger.Info("  Admin:      admin@kobotrack.com      / Admin123!")
	logging.Logger.Info("  Accountant: accountant@kobotrack.com / Accountant123!")
	logging.Logger.Warn("IMPORTANT: Change these passwords after first login!")

	if err := server.ListenAndServe(); err != nil {
		close(stopCh)
		logging.Logger.Fatal("Server failed", zap.Error(err))
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	// Use the new request logger middleware instead
	// (see internal/middleware/request_logger.go)
	return middleware.RequestLogger(next)

}
