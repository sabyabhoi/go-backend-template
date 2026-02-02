package api

import (
	"github.com/gin-gonic/gin"

	"github.com/sabyabhoi/backend-template/internal/api/handlers"
	"github.com/sabyabhoi/backend-template/internal/api/middleware"
	"github.com/sabyabhoi/backend-template/internal/auth"
	"github.com/sabyabhoi/backend-template/internal/config"
	"github.com/sabyabhoi/backend-template/internal/models"
	"github.com/sabyabhoi/backend-template/internal/webhooks"
	"github.com/sabyabhoi/backend-template/pkg/logger"
	"github.com/sabyabhoi/backend-template/pkg/response"
)

// Router holds all the dependencies for the HTTP router
type Router struct {
	engine       *gin.Engine
	cfg          *config.Config
	queries      *models.Queries
	jwtService   *auth.JWTService
	oauthService *auth.OAuthService
	processor    *webhooks.Processor
	log          *logger.Logger
}

// NewRouter creates a new Router instance
func NewRouter(
	cfg *config.Config,
	queries *models.Queries,
	jwtService *auth.JWTService,
	oauthService *auth.OAuthService,
	processor *webhooks.Processor,
	log *logger.Logger,
) *Router {
	// Set Gin mode based on log level
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	return &Router{
		engine:       engine,
		cfg:          cfg,
		queries:      queries,
		jwtService:   jwtService,
		oauthService: oauthService,
		processor:    processor,
		log:          log,
	}
}

// Setup configures all routes and middleware
func (r *Router) Setup() *gin.Engine {
	// Initialize middleware
	recoveryMiddleware := middleware.NewRecoveryMiddleware(r.log)
	loggerMiddleware := middleware.NewRequestLoggerMiddleware(r.log)
	corsMiddleware := middleware.NewCORSMiddleware(&r.cfg.CORS)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(&r.cfg.RateLimit)
	authMiddleware := middleware.NewAuthMiddleware(r.jwtService)

	// Apply global middleware
	r.engine.Use(recoveryMiddleware.Handler())
	r.engine.Use(loggerMiddleware.Handler())
	r.engine.Use(corsMiddleware.Handler())
	r.engine.Use(rateLimitMiddleware.Handler())

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(r.queries, r.jwtService, r.log)
	oauthHandler := handlers.NewOAuthHandler(r.queries, r.jwtService, r.oauthService, r.log)
	userHandler := handlers.NewUserHandler(r.queries, r.log)
	webhookHandler := handlers.NewWebhookHandler(r.processor, r.log)

	// Health check endpoint
	r.engine.GET("/health", r.healthCheck)

	// Public authentication routes
	authGroup := r.engine.Group("/auth")
	{
		// Traditional authentication
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)

		// OAuth authentication
		authGroup.GET("/google/login", oauthHandler.GoogleLogin)
		authGroup.GET("/google/callback", oauthHandler.GoogleCallback)
	}

	// Webhook routes (public, but with signature verification)
	r.engine.POST("/webhooks/:source", webhookHandler.Receive)

	// Protected API routes
	apiV1 := r.engine.Group("/api/v1")
	apiV1.Use(authMiddleware.RequireAuth())
	{
		// User routes
		users := apiV1.Group("/users")
		{
			users.GET("/me", userHandler.GetProfile)
			users.PUT("/me", userHandler.UpdateProfile)
			users.DELETE("/me", userHandler.DeleteAccount)
			users.POST("/me/link-google", oauthHandler.LinkGoogle)
		}
	}

	return r.engine
}

// healthCheck handles the health check endpoint
func (r *Router) healthCheck(c *gin.Context) {
	response.Success(c, gin.H{
		"status":  "healthy",
		"version": "1.0.0",
	})
}

// Engine returns the underlying Gin engine
func (r *Router) Engine() *gin.Engine {
	return r.engine
}
