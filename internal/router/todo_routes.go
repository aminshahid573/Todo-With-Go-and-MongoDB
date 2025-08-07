package router

import "net/http"

func (r *Router) setupTodoRoutes(mux *http.ServeMux) {
	protected := http.NewServeMux()

	protected.HandleFunc("GET /api/todos", r.todoHandler.GetTodosHandler)
	protected.HandleFunc("GET /api/todos/{id}", r.todoHandler.GetTodoByIDHandler)
	protected.HandleFunc("POST /api/todos", r.todoHandler.CreateTodoHandler)
	protected.HandleFunc("PUT /api/todos/{id}", r.todoHandler.UpdateTodoByIDHandler)
	protected.HandleFunc("DELETE /api/todos/{id}", r.todoHandler.DeleteTodoByIDHandler)

	protected.HandleFunc("PATCH /api/todos/{id}/complete", r.todoHandler.MarkTodoAsCompletedHandler)
	protected.HandleFunc("PATCH /api/todos/{id}/incomplete", r.todoHandler.MarkTodoAsInCompletedHandler)

	mux.Handle("/api/todos", r.authMiddleware(protected))
}
