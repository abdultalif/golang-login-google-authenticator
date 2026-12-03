package main

import (
	"context"
	"errors"
	"go-authenticator/internal/config"
	"go-authenticator/internal/delivery/http/handler"
	"go-authenticator/internal/delivery/http/router"
	"go-authenticator/internal/entity"
	"go-authenticator/internal/repository"
	"go-authenticator/internal/service"
	"go-authenticator/pkg/crypto"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("failed to load .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if err := db.AutoMigrate(&entity.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// Dependency injection
	aes, err := crypto.NewAESGCM(cfg.EncryptionKey)
	if err != nil {
		log.Fatalf("crypto: %v", err)
	}

	userRepo := repository.NewUserRepository(db)

	UserService := service.NewUserService(userRepo, aes, service.Config{
		Issuer:        cfg.Issuer,
		ResetURL:      cfg.ResetURL,
		TempTokenTTL:  cfg.TempTokenTTL,
		ResetTokenTTL: cfg.ResetTokenTTL,
	})

	router := router.NewRouter(handler.NewUserHandler(UserService))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		slog.Info("API berjalan", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	stop, cancelSig := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelSig()
	<-stop.Done()

	slog.Info("shutting down...")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "error", err)
	}
}
