package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"practice/internal/config"
	dbmodel "practice/internal/constant/model/db"
	"practice/internal/handler"
	"practice/internal/infrastructure"
	"practice/internal/repository"
	"practice/internal/security"
	"practice/internal/service"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("invalid configuration: %v", err)
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()
	db, err := infrastructure.NewPostgresPool(startupCtx, cfg.PostgresURL)
	if err != nil {
		logger.Fatalf("connect PostgreSQL: %v", err)
	}
	defer db.Close()
	if err := db.Ping(startupCtx); err != nil {
		logger.Fatalf("ping PostgreSQL: %v", err)
	}

	redisClient := infrastructure.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err := redisClient.Ping(startupCtx).Err(); err != nil {
		logger.Fatalf("ping Redis: %v", err)
	}
	defer redisClient.Close()

	repo := repository.NewPostgresRepository(db)
	sessions := repository.NewRedisSessionStore(redisClient)
	svc := service.NewUserService(repo, sessions)
	queries := dbmodel.New(db)
	categoryRepository := repository.NewCategoryRepository(queries)
	transactionRepository := repository.NewTransactionRepository(queries)
	analyticsRepository := repository.NewAnalyticsRepository(queries)
	categoryService := service.NewCategoryService(categoryRepository)
	transactionService := service.NewTransactionService(transactionRepository, categoryRepository)
	analyticsService := service.NewAnalyticsService(analyticsRepository)
	refreshes := repo
	tokens := security.NewTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTExpiration)
	auth := service.NewAuthService(repo, sessions, refreshes, security.NewPasswordHasher(0), tokens, cfg.SessionTTL)
	h := handler.NewWithFinance(svc, auth, categoryService, transactionService, analyticsService, tokens, sessions, logger)

	srv := &http.Server{Handler: h.Routes()}

	ln, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		log.Fatalf("cannot listen on %s: %v", cfg.HTTPAddr, err)
	}
	log.Printf("server listening on http://localhost%s", cfg.HTTPAddr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}
