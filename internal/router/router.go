package router

import (
	"net/http"

	"github.com/aminshahid573/todo-with-mongo/internal/handlers"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
)

type Router struct {
	authHandler        *handlers.AuthHandler
	userHandler        *handlers.UserHandler
	todoHandler        *handlers.TodoHandler
	authMiddleware     func(http.Handler) http.Handler
	deviceIDMiddleware func(http.Handler) http.Handler
	// FingerPrintMiddleware func(http.Handler) http.Handler
}

func New(
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	todoHandler *handlers.TodoHandler,
	jwtSecret,
	env string) *Router {
	return &Router{
		authHandler:        authHandler,
		userHandler:        userHandler,
		todoHandler:        todoHandler,
		authMiddleware:     middlewares.Auth(jwtSecret),
		deviceIDMiddleware: middlewares.DeviceIDMiddleware(env),
		// FingerPrintMiddleware: middlewares.FingerprintMiddleware,
	}
}

func (r *Router) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	r.setupAuthRoutes(mux)
	r.setupUserRoutes(mux)
	r.setupTodoRoutes(mux)

	return mux
}
