package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/lab-api/lab-api/internal/config"
	"github.com/lab-api/lab-api/internal/handlers"
	"github.com/lab-api/lab-api/internal/infrastructure/cache"
	cryptoprovider "github.com/lab-api/lab-api/internal/infrastructure/crypto"
	"github.com/lab-api/lab-api/internal/infrastructure/database"
	"github.com/lab-api/lab-api/internal/infrastructure/database/repositories"
	messagingprovider "github.com/lab-api/lab-api/internal/infrastructure/messaging"
	storageprovider "github.com/lab-api/lab-api/internal/infrastructure/storage"
	"github.com/lab-api/lab-api/internal/middleware"
	"github.com/lab-api/lab-api/internal/router"
	"github.com/lab-api/lab-api/internal/services"
	jwtutil "github.com/lab-api/lab-api/pkg/jwt"
)

func main() {
	cfg := config.Load()

	if cfg.IsDevelopment() {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if cfg.IsDevelopment() {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	log.Info().
		Str("env", cfg.ServerEnv).
		Str("port", cfg.ServerPort).
		Msg("starting lab-api server")

	if err := cfg.Validate(); err != nil {
		log.Fatal().Err(err).Msg("invalid configuration")
	}

	dbPool, err := database.NewPool(cfg.DatabaseURL, cfg.DatabaseMaxConns, cfg.DatabaseMinConns)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer dbPool.Close()

	redisCache, err := cache.NewRedisClient(cfg.RedisURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer redisCache.Close()

	healthHandler := handlers.NewHealthHandler(dbPool, redisCache.Client())
	jwtManager := jwtutil.NewManager(cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, "lab-api")
	cryptoProvider := cryptoprovider.NewAESCrypto(cfg.EncryptionKey)
	clientRepo := repositories.NewClientRepository(dbPool)
	catalogRepo := repositories.NewCatalogRepository(dbPool)
	orderRepo := repositories.NewOrderRepository(dbPool)
	resultRepo := repositories.NewResultRepository(dbPool)
	downloadRepo := repositories.NewDownloadRepository(dbPool)
	waMessageRepo := repositories.NewWhatsAppMessageRepository(dbPool)
	auditLogRepo := repositories.NewAuditLogRepository(dbPool)

	adminUserRepo := repositories.NewAdminUserRepository(dbPool)
	refreshTokenRepo := repositories.NewRefreshTokenRepository(dbPool)
	storage := storageprovider.NewSupabaseStorage(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseBucket)
	twilioProvider := messagingprovider.NewTwilioProvider(
		cfg.TwilioAccountSID,
		cfg.TwilioAuthToken,
		cfg.TwilioWhatsAppFrom,
		cfg.TwilioResultTemplateSID,
		cfg.TwilioCodeTemplateSID,
		cfg.TwilioOptInTemplateSID,
		cfg.TwilioWebhookURL,
	)
	notificationService := services.NewNotificationService(
		twilioProvider,
		waMessageRepo,
		clientRepo,
		cryptoProvider,
		cfg.LabName,
		cfg.DownloadBaseURL,
		cfg.IsTwilioEnabled(),
	)
	auditService := services.NewAuditService(auditLogRepo)
	clientService := services.NewClientService(clientRepo, cryptoProvider, auditService)
	catalogService := services.NewCatalogService(catalogRepo)
	orderService := services.NewOrderService(orderRepo, clientRepo, catalogRepo, auditService)
	resultService := services.NewResultService(resultRepo, orderRepo, downloadRepo, storage, cfg.DownloadLinkTTL, notificationService, auditService)
	downloadService := services.NewDownloadService(downloadRepo, resultRepo, storage, cfg.VerificationCodeTTL, 5*time.Minute, cfg.IsDevelopment(), notificationService, auditService)
	authService := services.NewAuthService(adminUserRepo, refreshTokenRepo, jwtManager, auditService)
	adminUserService := services.NewAdminUserService(adminUserRepo, refreshTokenRepo, auditService)
	clientHandler := handlers.NewClientHandler(clientService, notificationService)
	adminUserHandler := handlers.NewAdminUserHandler(adminUserService)
	auditHandler := handlers.NewAuditHandler(auditService)
	catalogHandler := handlers.NewCatalogHandler(catalogService)
	orderHandler := handlers.NewOrderHandler(orderService)
	resultHandler := handlers.NewResultHandler(resultService)
	downloadHandler := handlers.NewDownloadHandler(downloadService)
	authHandler := handlers.NewAuthHandler(authService)
	webhookHandler := handlers.NewWebhookHandler(notificationService)

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      "Lab API v1.0.0",
	})
	router.Setup(
		app,
		cfg,
		healthHandler,
		authHandler,
		adminUserHandler,
		auditHandler,
		clientHandler,
		catalogHandler,
		orderHandler,
		resultHandler,
		downloadHandler,
		webhookHandler,
		jwtManager,
		redisCache.Client(),
	)

	go func() {
		if err := app.Listen(":" + cfg.ServerPort); err != nil {
			log.Fatal().Err(err).Msg("server failed to start")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Error().Err(err).Msg("error during shutdown")
	}
	log.Info().Msg("server stopped")
}
