package router

import "net/http"

func (r *Router) setupTodoRoutes(mux *http.ServeMux) {
	protected := http.NewServeMux()

	protected.HandleFunc("POST /api/todos", r.todoHandler.CreateTodoHandler)

	mux.Handle("/api/todos", r.authMiddleware(protected))
}
