package router

import "net/http"

func (r *Router) setupUserRoutes(mux *http.ServeMux) {
	protected := http.NewServeMux()
	//public routes
	protected.HandleFunc("GET /api/users/me", r.userHandler.GetCurrentUserHandler)
	protected.HandleFunc("PATCH /api/users/me/change-name", r.userHandler.ChangeNameHandler)
	protected.HandleFunc("PATCH /api/users/me/change-password", r.userHandler.ChangePasswordHandler)
	protected.HandleFunc("GET /api/users/{id}", r.userHandler.GetUserByIdHandler)
	protected.HandleFunc("GET /api/users/sessions", r.userHandler.GetAllSessions)

	//admin routes
	protected.HandleFunc("PATCH /api/users/{id}/activate", r.userHandler.ActivateUserHandler)
	protected.HandleFunc("PATCH /api/users/{id}/deactivate", r.userHandler.DeactivateUserHandler)
	protected.HandleFunc("DELETE /api/users/{id}", r.userHandler.DeleteUserHandler)

	mux.Handle("/api/users/", r.deviceIDMiddleware(r.authMiddleware(protected)))
}
