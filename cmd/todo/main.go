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
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
	"github.com/aminshahid573/todo-with-mongo/internal/services"
)

func main() {
	cfg := config.MustLoad()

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

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := db.Close(ctx); err != nil {
			slog.Error("Failed to close database connection", "error", err)
		}
	}()

	// -----repositories begins--------
	authRepo := repositories.NewAuthRepository(db)
	tokenRepo := repositories.NewMongoTokenRepository(db)
	userRepo := repositories.NewUserRepository(db)

	//-----repositories end--------------

	// Initialize indexes
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := tokenRepo.EnsureIndexes(ctx); err != nil {
		slog.Error("Failed to ensure token indexes", "error", err)
		os.Exit(1)
	}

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

	userService := services.NewUserService(userRepo)

	//--------services end-------------

	//-------handlers begins----------
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserService(userService)

	//---------handlers end-----------

	authMiddleware := middlewares.Auth(cfg.JWTSecret)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth/register", authHandler.RegisterHandler)
	mux.HandleFunc("POST /api/auth/login", authHandler.LoginHandler)

	protected := http.NewServeMux()
	protected.HandleFunc("/api/auth/logout", authHandler.LogOutHandler)
	protected.HandleFunc("/api/auth/refresh-token", authHandler.RefreshTokenHandler)

	//user routes
	protected.HandleFunc("/api/auth/me", userHandler.GetCurrentUserHandler)
	protected.HandleFunc("/api/auth/me/change-name", userHandler.ChangeNameHandler)
	protected.HandleFunc("/api/auth/me/change-password", userHandler.ChangePasswordHandler)
	protected.HandleFunc("/api/auth/{id}", userHandler.GetUserByIdHandler)

	//admin routes
	protected.HandleFunc("/api/auth/{id}/activate", userHandler.ActivateUserHandler)
	protected.HandleFunc("/api/auth/{id}/deactivate", userHandler.DeactivateUserHandler)

	mux.Handle("/api/auth/", authMiddleware(protected))
	server := &http.Server{
		Addr:         cfg.HTTPServer.Addr,
		Handler:      middlewares.EnableCORS(mux),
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
