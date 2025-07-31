package router

import "net/http"

func (r *Router) setupAuthRoutes(mux *http.ServeMux) {
	// Public auth routes
	mux.HandleFunc("POST /api/auth/register", r.authHandler.RegisterHandler)
	mux.HandleFunc("POST /api/auth/login", r.authHandler.LoginHandler)

	// Protected auth routes
	protected := http.NewServeMux()
	protected.HandleFunc("POST /api/auth/logout", r.authHandler.LogOutHandler)
	protected.HandleFunc("POST /api/auth/refresh-token", r.authHandler.RefreshTokenHandler)
	mux.Handle("/api/auth/", r.authMiddleware(protected))
}
