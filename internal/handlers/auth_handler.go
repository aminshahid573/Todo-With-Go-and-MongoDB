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
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (ah *AuthHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {

	var req types.RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid json", err.Error())
		slog.Error("invalid json", "error=", err.Error())
		return
	}
	slog.Info("Received Register request", "from=", r.RemoteAddr)

	validate := validator.New()
	err = validate.Struct(req)

	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			utils.WriteValidationError(w, validationErrors)
			slog.Error("validation error", "error", validationErrors)
			return
		}
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request", "")
		return
	}

	userResponse, err := ah.authService.Register(r.Context(), req)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create user", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, userResponse, "User Registered Successfully")
}

func (ah *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req types.LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("Inavlid json", "error", err.Error())
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	validate := validator.New()
	err = validate.Struct(req)

	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			utils.WriteValidationError(w, validationErrors)
			slog.Error("validation error", "error", validationErrors)
			return
		}
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request", "")
		return
	}

	logedInUser, err := ah.authService.Login(r.Context(), req)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusUnauthorized, "Failed to login user", err.Error())
		return
	}

	ah.setRefreshTokenCookie(w, logedInUser.RefreshToken)

	utils.WriteSuccessResponse(w, http.StatusOK, logedInUser, "User Successfully LogedIn")
}

func (ah *AuthHandler) LogOutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		// If no cookie, user is already "logged out"
		slog.Warn("Logout but no cookie found")
		utils.WriteSuccessResponse(w, http.StatusOK, "", "User successfully logged out")
		return
	}

	refreshToken := cookie.Value

	// Attempt to delete from database
	err = ah.authService.Logout(r.Context(), refreshToken)
	if err != nil {
		slog.Error("Failed to revoke refresh token from database", "error", err)
		// Still clear the cookie but return an error status
		ah.clearRefreshTokenCookie(w)
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "Logout partially failed", "")
		return
	}

	// Clear the cookie
	ah.clearRefreshTokenCookie(w)
	slog.Info("Successfully log out")
	utils.WriteSuccessResponse(w, http.StatusOK, "", "User successfully logged out")
}

func (ah *AuthHandler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusUnauthorized, "No valid refresh token provided", "")
		return
	}
	incomingRefreshToken := cookie.Value

	tokenResponse, err := ah.authService.RefreshToken(r.Context(), incomingRefreshToken)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusUnauthorized, "Failed to refresh token", err.Error())
		return
	}

	ah.setRefreshTokenCookie(w, tokenResponse.RefreshToken)
	// Return only access token in response (don't expose refresh token in JSON)
	response := &types.TokenResponse{
		AccessToken: tokenResponse.AccessToken,
	}

	utils.WriteSuccessResponse(w, http.StatusOK, response, "Token refreshed successfully")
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
