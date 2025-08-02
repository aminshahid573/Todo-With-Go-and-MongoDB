// in middlewares/device_id.go

package middlewares

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// contextKey is custom type define in middleware/auth.go line 13
var DeviceIDKey contextKey = "deviceID"
var IPKey contextKey = "ipkey"
var UserAgentKey contextKey = "userAgenKey"

const (
	DeviceIDCookieName = "__Secure-device-id"
	// Use your service's environment config to set this
)

func DeviceIDMiddleware(env string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var deviceID string

			cookie, err := r.Cookie(DeviceIDCookieName)

			// If cookie exists and has a value, use it
			if err == nil && cookie.Value != "" {
				deviceID = cookie.Value
			} else {
				// Otherwise, create a new device ID and set the cookie
				deviceID = uuid.NewString()
				newCookie := &http.Cookie{
					Name:     DeviceIDCookieName,
					Value:    deviceID,
					Expires:  time.Now().Add(365 * 24 * time.Hour), // 1 year
					HttpOnly: true,
					Path:     "/",
				}

				if env == "production" {
					newCookie.Secure = true
					newCookie.SameSite = http.SameSiteNoneMode
				} else {
					//i am using https://localhost
					newCookie.Secure = true
					newCookie.SameSite = http.SameSiteNoneMode
					// newCookie.Secure = false
					// newCookie.SameSite = http.SameSiteLaxMode
				}

				http.SetCookie(w, newCookie)
			}

			ip := getClientIP(r)
			ua := r.UserAgent()
			// Add deviceID to the request context
			ctx := context.WithValue(r.Context(), DeviceIDKey, deviceID)
			ctx = context.WithValue(ctx, IPKey, ip)
			ctx = context.WithValue(ctx, UserAgentKey, ua)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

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
