package router

import "net/http"

func (r *Router) setupAuthRoutes(mux *http.ServeMux) {
	// Public auth routes that need fingerprint middleware
	mux.Handle("POST /api/auth/register",
		r.FingerPrintMiddleware(http.HandlerFunc(r.authHandler.RegisterHandler)))
	mux.Handle("POST /api/auth/login",
		r.FingerPrintMiddleware(http.HandlerFunc(r.authHandler.LoginHandler)))

	// Protected auth routes
	protected := http.NewServeMux()
	protected.HandleFunc("POST /api/auth/logout", r.authHandler.LogOutHandler)
	protected.HandleFunc("POST /api/auth/refresh-token", r.authHandler.RefreshTokenHandler)

	mux.Handle("/api/auth/", r.FingerPrintMiddleware(r.authMiddleware(protected)))

}
