package router

import (
	"net/http"

	"github.com/aminshahid573/todo-with-mongo/internal/handlers"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
)

type Router struct {
	authHandler *handlers.AuthHandler
	userHandler *handlers.UserHandler
	todoHandler *handlers.TodoHandler

	responseWriter *utils.ResponseWriter

	authMiddleware     func(http.Handler) http.Handler
	deviceIDMiddleware func(http.Handler) http.Handler
	// FingerPrintMiddleware func(http.Handler) http.Handler
}

func New(
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	todoHandler *handlers.TodoHandler,
	jwtSecret, env string,
	responseWriter *utils.ResponseWriter,
) *Router {
	return &Router{
		authHandler:        authHandler,
		userHandler:        userHandler,
		todoHandler:        todoHandler,
		authMiddleware:     middlewares.Auth(jwtSecret, responseWriter),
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
