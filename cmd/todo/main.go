package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/config"
	"github.com/aminshahid573/todo-with-mongo/internal/database"
	"github.com/aminshahid573/todo-with-mongo/internal/handlers"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/redis"
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
	"github.com/aminshahid573/todo-with-mongo/internal/router"
	"github.com/aminshahid573/todo-with-mongo/internal/services"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
)

func main() {
	cfg := config.MustLoad()

	//database configuration
	dbConfig := database.Config{
		URI:     cfg.Database.URI,
		Name:    cfg.Database.Name,
		Timeout: cfg.Database.Timeout,
	}

	db, err := database.New(&dbConfig)

	slog.Info("Connecting to database", "uri", dbConfig.URI)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	slog.Info("Successfully connected to database", "database", cfg.Database.Name)

	//load redis
	redisConfig := redis.New(cfg)
	if err := redisConfig.InitRedis(); err != nil {
		slog.Error("Failed to initialize Redis", "error", err)
		os.Exit(1)
	}

	slog.Info("Redis connected successfully")

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := db.Close(ctx); err != nil {
			slog.Error("Failed to close database connection", "error", err)
		} else {
			slog.Info("Database connection closed successfully")
		}

		if err := redisConfig.Client.Close(); err != nil {
			slog.Error("Error closing Redis connection", "error", err)
		} else {
			slog.Info("Redis connection closed successfully")
		}
	}()

	//test redis connection
	if err := redisConfig.TestRedisConnection(); err != nil {
		slog.Error("Redis connection test failed", "error", err)
		os.Exit(1)
	}

	//error handling
	responseWriter := utils.NewResponseWriter(slog.Default()) //TODO:: change to the actual logger

	// -----repositories begins--------
	authRepo := repositories.NewAuthRepository(db)
	tokenRepo := repositories.NewRedisTokenRepository(redisConfig.Client)
	userRepo := repositories.NewUserRepository(db)
	todoRepo := repositories.NewTodoRepository(db)

	//-----repositories end--------------

	//---------services begins---------
	authService, err := services.NewAuthService(
		authRepo,
		tokenRepo,
		cfg.JWTSecret,
		cfg.AccessTokenTTL,
		cfg.RefreshTokenTTL,
		cfg.Env,
	)

	if err != nil {
		slog.Error("Failed to create auth service", "error", err)
		os.Exit(1)
	}

	userService := services.NewUserService(userRepo, tokenRepo)
	todoService := services.NewTodoService(todoRepo)

	//--------services end-------------

	//-------handlers begins----------
	authHandler := handlers.NewAuthHandler(authService, responseWriter)
	userHandler := handlers.NewUserHandler(userService, responseWriter)
	todoHandler := handlers.NewTodoHandler(todoService, responseWriter)

	//---------handlers end-----------

	//router
	appRouter := router.New(authHandler, userHandler, todoHandler, cfg.JWTSecret, cfg.Env, responseWriter)
	handler := middlewares.EnableCORS(appRouter.SetupRoutes())

	server := &http.Server{
		Addr:         cfg.HTTPServer.Addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	slog.Info("Server is starting with HTTPS", "address", cfg.HTTPServer.Addr)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		err := server.ListenAndServeTLS("cert.pem", "key.pem")
		if err != nil && err != http.ErrServerClosed {
			slog.Error("Failed to Start Server", "error", err)
			os.Exit(1)
		}

	}()

	slog.Info("Server is ready to accept connections")

	<-done

	slog.Info("Received shutdown signal")
	slog.Info("Shutting down server gracefully")

	shutDownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = server.Shutdown(shutDownContext)

	if err != nil {
		slog.Error("Failed to shutdown the server", "error", err)
	} else {
		slog.Info("Server shutdown gracefully")
	}
}
