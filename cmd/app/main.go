// @title Subscription API
// @version 1.0
// @description API for managing subscriptions
// @host localhost:8080
// @BasePath /
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"

	"test/config"
	_ "test/docs"
	"test/internal/handler"
	"test/internal/repository"
	"test/internal/service"
	"test/migrations"
	"test/pkg/database"
	logger "test/pkg/loger"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.LoadConfig()

	if err := database.CreateDatabaseIfNotExists(cfg); err != nil {
		logger.Log.Fatal("Failed to create database", zap.Error(err))
	}

	db := database.NewPostgres(cfg)
	defer db.Close()

	if err := migrations.RunMigrations(cfg.GetDSN()); err != nil {
		logger.Log.Fatal("Failed to run migrations", zap.Error(err))
	}

	repo := repository.NewSubscriptionRepository(db)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionHandler(svc)

	r := chi.NewRouter()

	// fix #11: middleware для логирования HTTP запросов
	r.Use(handler.Logger)

	// fix: /total должен быть зарегистрирован ДО /{id} чтобы chi не перехватил его как id
	r.Get("/subscriptions/total", h.Total)

	r.Post("/subscriptions", h.Create)
	r.Get("/subscriptions", h.List)
	r.Get("/subscriptions/{id}", h.Get)
	r.Put("/subscriptions/{id}", h.Update)
	r.Delete("/subscriptions/{id}", h.Delete)

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	// fix #12: graceful shutdown для HTTP сервера
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Log.Info("Server started", zap.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	<-quit
	logger.Log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("Server stopped gracefully")
}
