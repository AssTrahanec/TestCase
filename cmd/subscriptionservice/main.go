package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httphandler "SubscriptionService/internal/http"
	"SubscriptionService/internal/infrastructure/config"
	"SubscriptionService/internal/infrastructure/database"
	"SubscriptionService/internal/infrastructure/logger"
	"SubscriptionService/internal/service"
	"SubscriptionService/internal/storage"
)

func main() {
	applicationLogger := logger.New("")

	cfg, err := config.Load()
	if err != nil {
		applicationLogger.WithError(err).Fatal("failed to load config")
	}

	ctx := context.Background()
	databasePool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		applicationLogger.WithError(err).Fatal("failed to connect to database")
	}
	defer databasePool.Close()

	subscriptionRepository := storage.NewSubscriptionRepository(databasePool)
	subscriptionService := service.NewSubscriptionService(subscriptionRepository)
	subscriptionHandler := httphandler.NewSubscriptionHandler(subscriptionService)
	router := httphandler.NewRouter(subscriptionHandler)

	httpServer := &http.Server{
		Addr:              cfg.ServerAddress,
		Handler:           router,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		applicationLogger.WithField("addr", cfg.ServerAddress).Info("starting http server")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			applicationLogger.WithError(err).Fatal("http server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	applicationLogger.Info("shutting down http server")
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		applicationLogger.WithError(err).Error("server shutdown error")
	}
	fmt.Println("server stopped")
}
