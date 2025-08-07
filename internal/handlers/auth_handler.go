package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/aminshahid573/todo-with-mongo/internal/services"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
	"github.com/go-playground/validator"
)

type AuthHandler struct {
	authService    *services.AuthService
	responseWriter *utils.ResponseWriter
}

func NewAuthHandler(authService *services.AuthService, responseWriter *utils.ResponseWriter) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
		responseWriter: responseWriter,
	}
}

func (ah *AuthHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {

	var req types.RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		ah.responseWriter.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request format")
		return
	}
	slog.Info("Received Register request", "from=", r.RemoteAddr)

	validate := validator.New()
	if err = validate.Struct(req); err != nil {
		ah.responseWriter.HandleError(w, err)
		return
	}

	userResponse, err := ah.authService.Register(r.Context(), req)
	if err != nil {
		ah.responseWriter.HandleError(w, err)
		return
	}

	ah.responseWriter.Success(w, http.StatusOK, userResponse, "User Registered Successfully")
}

func (ah *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req types.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ah.responseWriter.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request format")
		return
	}

	slog.Info("Received login request", "remote_addr", r.RemoteAddr, "email", req.Email)

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		ah.responseWriter.HandleError(w, err)
		return
	}

	loginResponse, err := ah.authService.Login(r.Context(), req)
	if err != nil {
		slog.Error("login failed", "error", err, "email", req.Email)
		ah.responseWriter.HandleError(w, err)
		return
	}

	ah.setRefreshTokenCookie(w, loginResponse.RefreshToken)

	ah.responseWriter.Success(w, http.StatusOK, loginResponse, "User Successfully LogedIn")
}

func (ah *AuthHandler) LogOutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		// If no cookie exists, consider user already logged out
		slog.Debug("logout attempt with no refresh token cookie")
		ah.clearRefreshTokenCookie(w)
		ah.responseWriter.Success(w, http.StatusOK, nil, "User successfully logged out")
		return
	}

	refreshToken := cookie.Value
	if refreshToken == "" {
		slog.Debug("logout attempt with empty refresh token")
		ah.clearRefreshTokenCookie(w)
		ah.responseWriter.Success(w, http.StatusOK, nil, "User successfully logged out")
		return
	}

	// Attempt to revoke the refresh token
	if err := ah.authService.Logout(r.Context(), refreshToken); err != nil {
		slog.Error("failed to revoke refresh token", "error", err)
		// Still clear the cookie even if database operation fails
		ah.clearRefreshTokenCookie(w)
		ah.responseWriter.HandleError(w, err)
		return
	}

	// Clear the cookie
	ah.clearRefreshTokenCookie(w)
	slog.Info("Successfully log out")
	ah.responseWriter.Success(w, http.StatusOK, nil, "User successfully logged out")
}

func (ah *AuthHandler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		slog.Debug("refresh token attempt with no cookie")
		ah.responseWriter.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "No valid refresh token provided")
		return
	}

	refreshToken := cookie.Value
	if refreshToken == "" {
		slog.Debug("refresh token attempt with empty cookie value")
		ah.responseWriter.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "No valid refresh token provided")
		return
	}

	tokenResponse, err := ah.authService.RefreshToken(r.Context(), refreshToken)
	if err != nil {
		slog.Error("token refresh failed", "error", err)
		// Clear potentially invalid cookie
		ah.clearRefreshTokenCookie(w)
		ah.responseWriter.HandleError(w, err)
		return
	}

	//set new refreshtoken as cookie
	ah.setRefreshTokenCookie(w, tokenResponse.RefreshToken)

	// Return only access token in response (don't expose refresh token in JSON)
	response := &types.TokenResponse{
		AccessToken: tokenResponse.AccessToken,
	}

	ah.responseWriter.Success(w, http.StatusOK, response, "Token refreshed successfully")
}

// LogoutAllDevicesHandler logs out user from all devices
func (ah *AuthHandler) LogoutAllDevicesHandler(w http.ResponseWriter, r *http.Request) {
	// This would typically require authentication middleware to get user ID
	// Assuming you have a way to get the current user ID from context
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		ah.responseWriter.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	if err := ah.authService.LogoutAllDevices(r.Context(), userID); err != nil {
		slog.Error("failed to logout from all devices", "error", err, "user_id", userID)
		ah.responseWriter.HandleError(w, err)
		return
	}

	// Clear current device's cookie as well
	ah.clearRefreshTokenCookie(w)
	ah.responseWriter.Success(w, http.StatusOK, nil, "Successfully logged out from all devices")
}

// Helper method for setting refresh token cookie
func (ah *AuthHandler) setRefreshTokenCookie(w http.ResponseWriter, value string) {
	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    value,
		Path:     "/",
		MaxAge:   int(ah.authService.RefreshTokenTTL.Seconds()),
		HttpOnly: true,
	}

	if ah.authService.Env == "production" {
		cookie.Secure = true
		cookie.SameSite = http.SameSiteNoneMode
	} else {
		cookie.Secure = false
		cookie.SameSite = http.SameSiteLaxMode
	}

	http.SetCookie(w, cookie)
}

// Helper method for clearing cookie
func (ah *AuthHandler) clearRefreshTokenCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	}

	if ah.authService.Env == "production" {
		cookie.Secure = true
		cookie.SameSite = http.SameSiteNoneMode
	} else {
		cookie.Secure = false
		cookie.SameSite = http.SameSiteLaxMode
	}

	http.SetCookie(w, cookie)
}
