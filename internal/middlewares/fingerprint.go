package middlewares

import (
	"context"
	"log/slog"
	"net"
	"net/http"

	"github.com/aminshahid573/todo-with-mongo/internal/utils"
)

// contextKey is custom type define in middleware/auth.go line 13
const FingerprintKey contextKey = "deviceFingerprint"

func FingerprintMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ua := r.UserAgent()
		ip := getClientIP(r)

		// Log the components for debugging
		slog.Debug("Fingerprint components",
			"user_agent", ua,
			"ip", ip,
			"x_forwarded_for", r.Header.Get("X-Forwarded-For"),
			"x_real_ip", r.Header.Get("X-Real-IP"),
			"remote_addr", r.RemoteAddr,
		)

		fingerprint := utils.HashStringWithSha256(ua + ip)

		slog.Debug("Generated fingerprint",
			"fingerprint", fingerprint,
			"path", r.URL.Path,
		)

		ctx := context.WithValue(r.Context(), FingerprintKey, fingerprint)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// func getClientIP(r *http.Request) string {
// 	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
// 		return ip
// 	}
// 	return r.RemoteAddr
// }

func getClientIP(r *http.Request) string {
	// Try multiple headers and log what we find
	if ip := r.Header.Get("CF-Connecting-IP"); ip != "" {
		slog.Debug("Using CF-Connecting-IP", "ip", ip)
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		slog.Debug("Using X-Real-IP", "ip", ip)
		return ip
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		slog.Debug("Using X-Forwarded-For", "ip", ip)
		return ip
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		slog.Debug("Using RemoteAddr (fallback)", "ip", r.RemoteAddr)
		return r.RemoteAddr // fallback
	}
	slog.Debug("Using RemoteAddr", "ip", host)
	return host

}
