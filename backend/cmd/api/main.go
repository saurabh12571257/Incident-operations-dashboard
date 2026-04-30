package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/saurabhdave/incident-management-system/backend/internal/app"
	"github.com/saurabhdave/incident-management-system/backend/internal/config"
	"github.com/saurabhdave/incident-management-system/backend/internal/httpapi"
	mongostore "github.com/saurabhdave/incident-management-system/backend/internal/repository/mongo"
	postgresstore "github.com/saurabhdave/incident-management-system/backend/internal/repository/postgres"
	redisstore "github.com/saurabhdave/incident-management-system/backend/internal/repository/redis"
)

func main() {
	logger := log.New(os.Stdout, "[ims] ", log.LstdFlags|log.Lmicroseconds)

	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("load config: %v", err)
	}

	ctx := context.Background()

	postgresStore, err := postgresstore.NewStore(ctx, cfg.PostgresDSN)
	if err != nil {
		logger.Fatalf("init postgres: %v", err)
	}
	defer postgresStore.Close()

	migrationPath, err := filepath.Abs(filepath.Join("migrations", "001_init.sql"))
	if err != nil {
		logger.Fatalf("resolve migration path: %v", err)
	}

	if err := postgresStore.RunMigrations(ctx, migrationPath); err != nil {
		logger.Fatalf("migrate postgres: %v", err)
	}

	signalStore, err := mongostore.NewSignalStore(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		logger.Fatalf("init mongo: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = signalStore.Close(shutdownCtx)
	}()

	if err := signalStore.EnsureIndexes(ctx); err != nil {
		logger.Fatalf("ensure mongo indexes: %v", err)
	}

	dashboardCache := redisstore.NewDashboardCache(cfg.RedisAddress)
	defer dashboardCache.Close()

	service := app.NewService(cfg, postgresStore, signalStore, dashboardCache, logger)
	if err := service.Start(ctx); err != nil {
		logger.Fatalf("start service: %v", err)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           httpapi.NewServer(service).Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Printf("backend listening on %s", cfg.HTTPAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("listen and serve: %v", err)
		}
	}()

	waitForShutdown(logger, server, service)
}

func waitForShutdown(logger *log.Logger, server *http.Server, service *app.Service) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Println("shutdown requested")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("http shutdown error: %v", err)
	}

	if err := service.Shutdown(shutdownCtx); err != nil {
		logger.Printf("service shutdown error: %v", err)
	}
}
