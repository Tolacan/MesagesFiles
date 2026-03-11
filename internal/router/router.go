package router

import (
	"github.com/gofiber/fiber/v2"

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
	clientHandler *handlers.ClientHandler,
	catalogHandler *handlers.CatalogHandler,
	orderHandler *handlers.OrderHandler,
	resultHandler *handlers.ResultHandler,
	downloadHandler *handlers.DownloadHandler,
	webhookHandler *handlers.WebhookHandler,
	jwtManager *jwtutil.Manager,
) {
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())
	app.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	api := app.Group("/api/v1")

	api.Get("/health", healthHandler.Check)

	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)

	clients := api.Group("/clients", middleware.AuthRequired(jwtManager))
	clients.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), clientHandler.Create)
	clients.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), clientHandler.List)
	clients.Get("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), clientHandler.GetByID)
	clients.Put("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), clientHandler.Update)
	clients.Patch("/:id/suspend", middleware.RequireRoles(entities.AdminRoleSuperAdmin), clientHandler.Suspend)
	clients.Post("/:id/resend-optin", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), clientHandler.ResendOptIn)

	catalog := api.Group("/catalog", middleware.AuthRequired(jwtManager))
	catalog.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), catalogHandler.List)
	catalog.Get("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), catalogHandler.GetByID)
	catalog.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), catalogHandler.Create)
	catalog.Put("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), catalogHandler.Update)
	catalog.Delete("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin), catalogHandler.Delete)

	orders := api.Group("/orders", middleware.AuthRequired(jwtManager))
	orders.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleReceptionist), orderHandler.Create)
	orders.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), orderHandler.List)
	orders.Get("/:id", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), orderHandler.GetByID)
	orders.Patch("/:id/status", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist, entities.AdminRoleReceptionist), orderHandler.UpdateStatus)

	results := api.Group("/results", middleware.AuthRequired(jwtManager))
	results.Post("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.Upload)
	results.Get("", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.List)
	results.Post("/:id/verify", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.Verify)
	results.Post("/:id/publish", middleware.RequireRoles(entities.AdminRoleSuperAdmin, entities.AdminRoleChemist), resultHandler.Publish)

	download := api.Group("/download")
	download.Get("/:token", downloadHandler.Initiate)
	download.Post("/:token/verify", downloadHandler.Verify)

	webhooks := api.Group(
		"/webhooks/twilio",
		middleware.TwilioSignatureValidation(cfg.TwilioAuthToken, cfg.IsDevelopment()),
	)
	webhooks.Post("", webhookHandler.Incoming)
	webhooks.Post("/status", webhookHandler.Status)
	webhooks.Post("/incoming", webhookHandler.Incoming)
}
