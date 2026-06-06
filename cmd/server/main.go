package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/faizalardhi16/go-clean-arch/internal/config"
	"github.com/faizalardhi16/go-clean-arch/internal/infrastructure/database"
	"github.com/faizalardhi16/go-clean-arch/internal/infrastructure/repository"
	"github.com/faizalardhi16/go-clean-arch/internal/application/usecase"
	"github.com/faizalardhi16/go-clean-arch/internal/presentation/handler"
	"github.com/faizalardhi16/go-clean-arch/internal/presentation/router"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	userRepo := repository.NewUserRepository(db, cfg.DatabaseType)
	userUC := usecase.NewUserUseCase(userRepo)
	userHandler := handler.NewUserHandler(userUC)
	healthHandler := handler.NewHealthHandler()

	r := router.Setup(healthHandler, userHandler)

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.AppHost, cfg.AppPort),
		Handler: r,
	}

	go func() {
		log.Printf("Server starting on %s:%s", cfg.AppHost, cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}
