package router

import "net/http"

func (r *Router) setupTodoRoutes(mux *http.ServeMux) {
	protected := http.NewServeMux()

	protected.HandleFunc("POST /api/todos", r.authHandler.LogOutHandler)

	mux.Handle("/api/todos/", r.authMiddleware(protected))
}
