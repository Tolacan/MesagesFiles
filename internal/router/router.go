package router

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/lab-api/lab-api/internal/config"
	"github.com/lab-api/lab-api/internal/domain/entities"
	"github.com/lab-api/lab-api/internal/handlers"
	"github.com/lab-api/lab-api/internal/middleware"
	jwtutil "github.com/lab-api/lab-api/pkg/jwt"
)

func Setup(
	app *fiber.App,
	cfg *config.Config,
	healthHandler *handlers.HealthHandler,
	authHandler *handlers.AuthHandler,
	adminUserHandler *handlers.AdminUserHandler,
	auditHandler *handlers.AuditHandler,
	clientHandler *handlers.ClientHandler,
	catalogHandler *handlers.CatalogHandler,
	orderHandler *handlers.OrderHandler,
	resultHandler *handlers.ResultHandler,
	downloadHandler *handlers.DownloadHandler,
	webhookHandler *handlers.WebhookHandler,
	jwtManager *jwtutil.Manager,
	redisClient *redis.Client,
) {
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())
	app.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	api := app.Group("/api/v1")

	api.Get("/health", healthHandler.Check)

	authRateLimiter := middleware.NewRedisRateLimiter(redisClient, middleware.RateLimiterConfig{
		Prefix:       "auth",
		Max:          5,
		Window:       time.Minute,
		KeyGenerator: middleware.RateLimitKeyByIP,
	})

	auth := api.Group("/auth")
	auth.Post("/register", authRateLimiter, authHandler.Register)
	auth.Post("/login", authRateLimiter, authHandler.Login)
	auth.Post("/refresh", authRateLimiter, authHandler.Refresh)
	auth.Post("/logout", middleware.AuthRequired(jwtManager), authHandler.Logout)

	protected := []fiber.Handler{
		middleware.AuthRequired(jwtManager),
		middleware.NewRedisRateLimiter(redisClient, middleware.RateLimiterConfig{
			Prefix:       "api",
			Max:          60,
			Window:       time.Minute,
			KeyGenerator: middleware.RateLimitKeyByUserID,
		}),
	}

	admin := api.Group("/admin", protected...)
	adminUsers := admin.Group("/users", middleware.RequireRoles(entities.AdminRoleSuperAdmin))
	adminUsers.Post("", adminUserHandler.Create)
	adminUsers.Get("", adminUserHandler.List)
	adminUsers.Get("/:id", adminUserHandler.GetByID)
	adminUsers.Put("/:id", adminUserHandler.Update)
	adminUsers.Patch("/:id/deactivate", adminUserHandler.Deactivate)
	admin.Get("/audit", middleware.RequireRoles(entities.AdminRoleSuperAdmin), auditHandler.List)

	clients := api.Group("/clients", protected...)
	clients.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), clientHandler.Create)
	clients.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), clientHandler.List)
	clients.Get("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), clientHandler.GetByID)
	clients.Put("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), clientHandler.Update)
	clients.Patch("/:id/suspend", middleware.RequireRoles(entities.AdminRoleSuperAdmin), clientHandler.Suspend)
	clients.Post("/:id/resend-optin", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), clientHandler.ResendOptIn)

	catalog := api.Group("/catalog", protected...)
	catalog.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), catalogHandler.List)
	catalog.Get("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), catalogHandler.GetByID)
	catalog.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), catalogHandler.Create)
	catalog.Put("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), catalogHandler.Update)
	catalog.Delete("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin), catalogHandler.Delete)

	orders := api.Group("/orders", protected...)
	orders.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), orderHandler.Create)
	orders.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), orderHandler.List)
	orders.Get("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), orderHandler.GetByID)
	orders.Patch("/:id/status", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), orderHandler.UpdateStatus)

	results := api.Group("/results", protected...)
	results.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.Upload)
	results.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.List)
	results.Post("/:id/verify", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.Verify)
	results.Post("/:id/publish", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.Publish)

	download := api.Group("/download", middleware.NewRedisRateLimiter(redisClient, middleware.RateLimiterConfig{
		Prefix:       "download",
		Max:          10,
		Window:       time.Minute,
		KeyGenerator: middleware.RateLimitKeyByIP,
	}))
	download.Get("/:token", downloadHandler.Initiate)
	download.Post("/:token/verify", downloadHandler.Verify)

	webhooks := api.Group(
		"/webhooks/twilio",
		middleware.NewRedisRateLimiter(redisClient, middleware.RateLimiterConfig{
			Prefix:       "webhook_twilio",
			Max:          100,
			Window:       time.Minute,
			KeyGenerator: middleware.RateLimitKeyByIP,
		}),
		middleware.TwilioSignatureValidation(cfg.TwilioAuthToken, cfg.IsDevelopment()),
	)
	webhooks.Post("", webhookHandler.Incoming)
	webhooks.Post("/status", webhookHandler.Status)
	webhooks.Post("/incoming", webhookHandler.Incoming)
}
