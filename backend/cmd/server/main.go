package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"confiq/internal/audit"
	"confiq/internal/auth"
	"confiq/internal/backup"
	"confiq/internal/config"
	"confiq/internal/configs"
	"confiq/internal/configtypes"
	"confiq/internal/database"
	"confiq/internal/endpoints"
	"confiq/internal/groups"
	"confiq/internal/logger"
	"confiq/internal/middleware"
	"confiq/internal/ratelimit"
	"confiq/internal/router"
	"confiq/internal/settings"
	"confiq/internal/systemstatus"
	"confiq/internal/users"
	"confiq/internal/warp"
)

func main() {
	startedAt := time.Now()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		return
	}
	logger.Init(cfg.LogLevel)
	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("failed to get sql.DB from gorm", "error", err)
		return
	}

	if err := database.RunMigrations(sqlDB); err != nil {
		slog.Error("failed to apply migrations", "error", err)
		return
	}
	// Repositories
	userRepo := users.NewRepository(db)
	groupRepo := groups.NewRepository(db)
	endpointRepo := endpoints.NewRepository(db)
	configTypeRepo := configtypes.NewRepository(db)
	configRepo := configs.NewRepository(db)
	auditRepo := audit.NewRepository(db)
	auditService := audit.NewService(auditRepo)

	var shutdown func()
	backupService, err := backup.NewService(cfg, db, auditService, func() {
		if shutdown != nil {
			shutdown()
		}
	})
	if err != nil {
		slog.Error("failed to initialize backups", "error", err)
		return
	}
	backupService.StartScheduler(context.Background())

	// Services
	userService := users.NewService(userRepo, groupRepo, cfg, auditService)
	groupService := groups.NewService(
		groupRepo,
		endpointRepo,
		auditService,
	)
	endpointService := endpoints.NewService(endpointRepo, auditService)
	configTypeService := configtypes.NewService(configTypeRepo, auditService)
	generator := warp.NewGenerator()
	configService := configs.NewService(
		configRepo,
		userRepo,
		endpointRepo,
		configTypeRepo,
		generator,
		auditService,
	)
	if err := userService.EnsureAdmin(cfg.AdminUsername, cfg.AdminPassword); err != nil {
		slog.Error("failed to ensure admin user", "error", err)
		return
	}
	jwtService := auth.NewJWT(cfg.JWTSecret, cfg.JWTExpire)
	authService := auth.NewService(userService, jwtService, auditService)
	loginGuard := ratelimit.NewLoginGuard()

	// Handlers
	userHandler := users.NewHandler(userService, jwtService)
	groupHandler := groups.NewHandler(groupService)
	endpointHandler := endpoints.NewHandler(endpointService)
	configTypeHandler := configtypes.NewHandler(configTypeService)
	configHandler := configs.NewHandler(configService)
	authHandler := auth.NewHandler(authService, loginGuard, auditService)
	stepUpHandler := auth.NewStepUpHandler(authService, jwtService, loginGuard, auditService)

	auditHandler := audit.NewHandler(auditService)
	backupHandler := backup.NewHandler(backupService)
	systemStatusHandler := systemstatus.NewHandler(systemstatus.NewService(startedAt, cfg.DatabasePath, cfg.AppVersion))
	settingsHandler := settings.NewHandler(cfg)

	authMiddleware := middleware.NewAuth(jwtService, userService)
	stepUpMiddleware := middleware.RequireStepUp(jwtService)

	// Router
	r := router.New(userHandler, groupHandler, endpointHandler, configHandler, configTypeHandler, authHandler, auditHandler, backupHandler, systemStatusHandler, settingsHandler, authMiddleware, stepUpHandler, stepUpMiddleware)

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Handler: r,
	}

	shutdown = func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
		}
	}

	slog.Info(
		"starting application",
		"name", cfg.AppName,
		"version", cfg.AppVersion,
		"env", cfg.AppEnv,
		"address", server.Addr,
	)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server stopped", "error", err)
	}
}
