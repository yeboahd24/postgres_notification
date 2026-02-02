package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pg-notify-poc/internal/config"
	"pg-notify-poc/internal/database"
	"pg-notify-poc/internal/handler"
	"pg-notify-poc/internal/hub"
	"pg-notify-poc/internal/repository"
	"pg-notify-poc/internal/server"
	"pg-notify-poc/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create root context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize database pool
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Test database connection
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL")

	// Initialize notification hub
	notificationHub := hub.New()

	// Start hub in background
	go notificationHub.Run()

	// Start database listener in background
	go func() {
		if err := database.Listen(ctx, pool, cfg.Database, notificationHub); err != nil {
			log.Printf("Database listener error: %v", err)
		}
	}()

	// Initialize repositories
	userRepo := repository.NewUser(pool)
	orderRepo := repository.NewOrder(pool)

	// Initialize services
	notificationService := service.NewNotification(pool, notificationHub)
	userService := service.NewUser(userRepo, notificationService)
	orderService := service.NewOrder(orderRepo, notificationService)

	// Initialize handlers
	handlers := handler.New(handler.Dependencies{
		Pool:                pool,
		Hub:                 notificationHub,
		UserService:         userService,
		OrderService:        orderService,
		NotificationService: notificationService,
	})

	// Create and start server
	srv := server.New(cfg.Server, handlers)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("🛑 Shutting down gracefully...")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}

		cancel()
	}()

	log.Printf("🚀 Server starting on http://localhost%s", cfg.Server.Port)
	if err := srv.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}