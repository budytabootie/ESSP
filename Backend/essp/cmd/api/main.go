package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/essp/essp/api/openapi" // swagger docs
	"github.com/essp/essp/internal/api/compatibility/adyen"
	"github.com/essp/essp/internal/api/compatibility/stripe"
	"github.com/essp/essp/internal/core/provider"
	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/core/webhook"
	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/modules/compliance"
	"github.com/essp/essp/internal/modules/currency"
	"github.com/essp/essp/internal/modules/customs"
	"github.com/essp/essp/internal/modules/identity"
	"github.com/essp/essp/internal/modules/notification"
	"github.com/essp/essp/internal/modules/payment"
	"github.com/essp/essp/internal/modules/shipping"
	"github.com/essp/essp/internal/modules/tax"
	"github.com/essp/essp/internal/platform/admin"
	"github.com/essp/essp/internal/platform/async"
	"github.com/essp/essp/internal/platform/auth"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/essp/essp/internal/platform/tenant"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title ESSP API
// @version 1.0
// @description External Service Simulation Platform API
// @termsOfService http://swagger.io/terms/

// @contact.name ESSP Team
// @contact.url https://essp.example.com
// @contact.email support@essp.example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and API key.

func main() {
	// Load configuration
	cfg, err := config.Load("configs")
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	// Initialize logger
	log := logger.New(&cfg.Logging)
	log.Info("starting ESSP API server", "environment", cfg.App.Environment, "version", "dev")

	// Initialize database
	ctx := context.Background()
	db, err := database.NewPool(ctx, &cfg.Database, log)
	if err != nil {
		log.Error("failed to connect to database", "error", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	// Initialize Redis (optional)
	var redisClient *redis.Client
	if cfg.Redis.Host != "" {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addr(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
			PoolSize: cfg.Redis.PoolSize,
		})
		// Test connection
		if err := redisClient.Ping(ctx).Err(); err != nil {
			log.Warn("redis connection failed, continuing without cache", "error", err.Error())
			redisClient = nil
		} else {
			log.Info("redis connected", "host", cfg.Redis.Host, "port", cfg.Redis.Port)
			defer redisClient.Close()
		}
	}

	// Initialize services
	authSvc := auth.NewService(db, log, &cfg.Auth)
	tenantSvc := tenant.NewService(db, log)
	scenarioRepo := scenario.NewDBRepository(db)
	scenarioEngine := scenario.NewEngine(scenarioRepo)
	providerRegistry := provider.NewRegistry(db)
	_ = webhook.NewEngine(db, log) // webhookEngine - ponytail: integrate with event dispatcher
	rateLimiter := middleware.NewRateLimiter(redisClient, db, log, middleware.RateLimitConfig{
		Enabled:           cfg.RateLimit.Enabled,
		RequestsPerMinute: cfg.RateLimit.RequestsPerMinute,
		Burst:             cfg.RateLimit.Burst,
	})
	defer rateLimiter.Close()

	// Initialize modules
	paymentSvc := payment.NewService(db, log, scenarioEngine)
	paymentSvc.SetEventPublisher(async.NewDBEventPublisher(db))
	paymentHandler := payment.NewHandler(paymentSvc, log, db, providerRegistry)

	// Initialize Stripe compatibility adapter
	stripeAdapter := stripe.NewStripeAdapter(db, log, paymentSvc, scenarioEngine)
	stripeHandler := stripe.NewStripeHandler(stripeAdapter, log, db)

	// Initialize Adyen compatibility adapter
	adyenAdapter := adyen.NewAdyenAdapter(db, log, paymentSvc, scenarioEngine)
	adyenHandler := adyen.NewAdyenHandler(adyenAdapter, log, db)

	taxSvc := tax.NewService(db, log, scenarioEngine)
	taxHandler := tax.NewHandler(taxSvc, log, db)

	shippingSvc := shipping.NewService(db, log, scenarioEngine)
	shippingHandler := shipping.NewHandler(shippingSvc, log, db)

	customsSvc := customs.NewService(db, log, scenarioEngine)
	customsHandler := customs.NewHandler(customsSvc, log, db)

	complianceSvc := compliance.NewService(db, log, scenarioEngine)
	complianceHandler := compliance.NewHandler(complianceSvc, log, db)

	// Initialize currency
	currencySvc := currency.NewService(db, log, scenarioEngine)
	currencyHandler := currency.NewHandler(currencySvc, log, db)

	// Initialize notification
	notificationSvc := notification.NewService(db, log, scenarioEngine)
	notificationHandler := notification.NewHandler(notificationSvc, log, db)

	// Initialize identity
	identitySvc := identity.NewService(db, log, scenarioEngine)
	identityHandler := identity.NewHandler(identitySvc, log, db, providerRegistry)

	// Initialize admin
	adminSvc := admin.NewAdminService(db, log)
	adminHandler := admin.NewHandler(db, log, adminSvc)

	// Adapter to convert AdminService.ValidateAdminToken to middleware.AdminTokenValidatorFunc
	adminTokenValidator := middleware.AdminTokenValidatorFunc(func(ctx context.Context, token string) (middleware.AdminTokenUser, error) {
		return adminSvc.ValidateAdminToken(ctx, token)
	})

	// Initialize middleware
	mw := middleware.NewMiddleware(log, authSvc, tenantSvc, &cfg.Auth, &cfg.RateLimit, rateLimiter, adminTokenValidator)

	// Initialize router
	router := chi.NewRouter()

	// Debug middleware - FIRST to catch all requests
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Printf(">>> DEBUG: %s %s\n", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
			fmt.Printf("<<< DEBUG: %s %s -> %d\n", r.Method, r.URL.Path, 0)
		})
	})

	// CORS middleware with debug
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Printf("CORS middleware BEFORE: %s %s\n", r.Method, r.URL.Path)
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "3600")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
			fmt.Printf("CORS middleware AFTER: %s %s\n", r.Method, r.URL.Path)
		})
	})

	// Global middleware
	router.Use(mw.RequestID)
	// router.Use(mw.Logger)  // Temporarily disabled for debugging
	router.Use(mw.Recoverer)
	router.Use(chimw.RealIP)
	router.Use(chimw.RequestID)
	router.Use(chimw.Timeout(30 * time.Second))

	// Health checks (no auth required)
	router.Get("/health", healthHandler)
	router.Get("/ready", readyHandler(db))

	// Swagger UI (no auth required)
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	// Test route - explicit handler to debug
	router.Get("/test-route", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("test route works"))
	})

	// API routes with authentication
	router.Route("/v1", func(r chi.Router) {
		r.Use(mw.Auth)
		r.Use(mw.TenantResolver)
		r.Use(mw.RateLimit)

		// Payment routes (Unified API)
		paymentHandler.RegisterRoutes(r)

		// Tax routes
		taxHandler.RegisterRoutes(r)

		// Shipping routes
		shippingHandler.RegisterRoutes(r)

		// Customs routes
		customsHandler.RegisterRoutes(r)

		// Compliance routes
		complianceHandler.RegisterRoutes(r)

		// Currency routes
		currencyHandler.RegisterRoutes(r)

		// Notification routes
		notificationHandler.RegisterRoutes(r)

		// Identity routes
		identityHandler.RegisterRoutes(r)

		// Stripe Compatibility API
		stripeHandler.RegisterRoutes(r)

		// Adyen Compatibility API
		adyenHandler.RegisterRoutes(r)
	})

	// Admin routes - public auth endpoints (no middleware)
	router.Route("/admin", func(r chi.Router) {
		// Auth endpoints (public)
		r.Post("/auth/login", adminHandler.Login)
		r.Post("/auth/logout", adminHandler.Logout)

		// Protected admin routes (require admin auth)
		r.Group(func(r chi.Router) {
			r.Use(mw.AdminAuth(log, cfg.Admin.Token, adminTokenValidator))

			// Auth endpoint that requires token
			r.Get("/auth/me", adminHandler.Me)

			// Tenants
			r.Get("/tenants", adminHandler.ListTenants)
			r.Post("/tenants", adminHandler.CreateTenant)
			r.Get("/tenants/{id}", adminHandler.GetTenant)
			r.Put("/tenants/{id}", adminHandler.UpdateTenant)

			// Environments
			r.Get("/tenants/{tenant_id}/environments", adminHandler.ListEnvironments)
			r.Post("/tenants/{tenant_id}/environments", adminHandler.CreateEnvironment)
			r.Put("/tenants/{tenant_id}/environments/{id}", adminHandler.UpdateEnvironment)
			r.Delete("/tenants/{tenant_id}/environments/{id}", adminHandler.DeleteEnvironment)

			// API Keys (tenant-scoped, and environment-scoped for the dashboard)
			r.Get("/tenants/{tenant_id}/api-keys", adminHandler.ListAPIKeys)
			r.Post("/tenants/{tenant_id}/api-keys", adminHandler.CreateAPIKey)
			r.Delete("/tenants/{tenant_id}/api-keys/{key_id}", adminHandler.RevokeAPIKey)
			r.Get("/tenants/{tenant_id}/environments/{env_id}/api-keys", adminHandler.ListAPIKeys)
			r.Post("/tenants/{tenant_id}/environments/{env_id}/api-keys", adminHandler.CreateAPIKey)
			r.Delete("/tenants/{tenant_id}/environments/{env_id}/api-keys/{key_id}", adminHandler.RevokeAPIKey)

			// Provider Configurations
			r.Get("/tenants/{tenant_id}/environments/{env_id}/provider-configs", adminHandler.ListProviderConfigs)
			r.Post("/tenants/{tenant_id}/environments/{env_id}/provider-configs", adminHandler.CreateProviderConfig)
			r.Put("/tenants/{tenant_id}/environments/{env_id}/provider-configs/{id}", adminHandler.UpdateProviderConfig)
			r.Delete("/tenants/{tenant_id}/environments/{env_id}/provider-configs/{id}", adminHandler.DeleteProviderConfig)

			// Overview (dashboard summary)
			r.Get("/overview", adminHandler.Overview)

			// Transactions (read-only)
			r.Get("/transactions", adminHandler.ListTransactions)
			r.Get("/tenants/{tenant_id}/transactions", adminHandler.ListTenantTransactions)

			// Audit Logs (read-only)
			r.Get("/audit-logs", adminHandler.ListAuditLogs)
			r.Get("/tenants/{tenant_id}/audit-logs", adminHandler.ListTenantAuditLogs)

			// Admin Users
			r.Get("/users", adminHandler.ListAdminUsers)
			r.Post("/users", adminHandler.CreateAdminUser)
			r.Get("/users/{id}", adminHandler.GetAdminUser)
			r.Put("/users/{id}", adminHandler.UpdateAdminUser)
			r.Delete("/users/{id}", adminHandler.DeleteAdminUser)

			// Modules & Providers (read-only)
			r.Get("/modules", adminHandler.ListModules)
			r.Get("/providers", adminHandler.ListProviders)

			// Scenarios
			r.Get("/scenarios", adminHandler.ListScenarios)
			r.Post("/scenarios", adminHandler.CreateScenario)
			r.Get("/scenarios/{id}", adminHandler.GetScenario)
			r.Put("/scenarios/{id}", adminHandler.UpdateScenario)
			r.Delete("/scenarios/{id}", adminHandler.DeleteScenario)

			// Webhooks
			r.Get("/tenants/{tenant_id}/environments/{env_id}/webhooks", adminHandler.ListWebhooks)
			r.Post("/tenants/{tenant_id}/environments/{env_id}/webhooks", adminHandler.CreateWebhook)
			r.Get("/tenants/{tenant_id}/environments/{env_id}/webhooks/{id}/deliveries", adminHandler.ListWebhookDeliveries)
			r.Put("/tenants/{tenant_id}/environments/{env_id}/webhooks/{id}", adminHandler.UpdateWebhook)
			r.Delete("/tenants/{tenant_id}/environments/{env_id}/webhooks/{id}", adminHandler.DeleteWebhook)
		})
	})

	// DEBUG: Print all registered routes
	fmt.Println("=== REGISTERED ROUTES ===")
	walkFunc := func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		fmt.Printf("  %s %s\n", method, route)
		return nil
	}
	chi.Walk(router, walkFunc)
	fmt.Println("=========================")

	// Create server
	server := &http.Server{
		Addr:         cfg.App.Host + ":" + strconv.Itoa(cfg.App.Port),
		Handler:      router,
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
		IdleTimeout:  cfg.App.IdleTimeout,
	}

	// Start server
	go func() {
		log.Info("server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err.Error())
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("server forced to shutdown", "error", err.Error())
		os.Exit(1)
	}

	log.Info("server exited")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"essp-api"}`))
}

func readyHandler(db *database.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Health(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not ready","reason":"database unavailable"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	}
}

func placeholderHandler(requiredScope string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// In real implementation, use middleware.RequireScope(requiredScope)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{},"meta":{"message":"placeholder - not implemented yet"}}`))
	}
}
