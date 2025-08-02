package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
)

type AuthService struct {
	authRepo        repositories.AuthRepository
	tokenRepo       repositories.TokenRepository
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Env             string
}

func NewAuthService(authRepo repositories.AuthRepository, tokenRepo repositories.TokenRepository, jwtSecret, accessTokenTtl, refreshTokenTtl, env string) (*AuthService, error) {
	parsedAccessTtl, err := time.ParseDuration(accessTokenTtl)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT expiry duration: %w", err)
	}
	parsedRefreshTtl, err := time.ParseDuration(refreshTokenTtl)

	if err != nil {
		return nil, fmt.Errorf("invalid JWT expiry duration: %w", err)
	}
	return &AuthService{
		authRepo:        authRepo,
		tokenRepo:       tokenRepo,
		JWTSecret:       jwtSecret,
		AccessTokenTTL:  parsedAccessTtl,
		RefreshTokenTTL: parsedRefreshTtl,
		Env:             env,
	}, nil
}

func (as *AuthService) Register(ctx context.Context, req types.RegisterRequest) (*types.UserResponse, error) {

	existingUser, err := as.authRepo.FindByEmail(ctx, req.Email)

	if err == nil && existingUser != nil {
		slog.Error("user with email already exists", "email", req.Email)
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	if err != nil && !errors.Is(err, repositories.ErrUserNotFound) {
		slog.Error("failed to check existing use", "error", err)
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	hashedPass, err := utils.HashPassword(req.Password)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.UserModel{
		Email:    req.Email,
		Password: hashedPass,
		Name:     req.Name,
		IsActive: true,
		Role:     "user",
	}

	err = as.authRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to register user :%w", err)
	}

	return &types.UserResponse{
		ID:          user.GetId(),
		Email:       user.Email,
		Name:        user.Name,
		IsActive:    user.IsActive,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		LastLoginAt: user.LastLoginAt,
		Role:        user.Role,
	}, nil

}

func (as *AuthService) Login(ctx context.Context, req types.LoginRequest) (*types.LoginResponse, error) {

	existingUser, err := as.authRepo.FindByEmail(ctx, req.Email)

	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			slog.Error("User not found", "email", req.Email)
			return nil, fmt.Errorf("user with email %s does not exist", req.Email)
		}
		slog.Error("Failed to find user", "email", req.Email)
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	if !existingUser.IsActive {
		slog.Error("User account is deactivated")
		return nil, fmt.Errorf("user account is deactivated")
	}

	err = utils.CheckHashedPassword(existingUser.Password, req.Password)
	if err != nil {
		slog.Error("Invalid credentials")
		return nil, fmt.Errorf("invalid credentials")
	}

	if err := as.authRepo.UpdateLastLogin(ctx, existingUser.ID); err != nil {
		slog.Warn("failed to update last login", "error", err, "user_id", existingUser.ID.Hex())
	}

	deviceID, ok := ctx.Value(middlewares.DeviceIDKey).(string)
	if !ok || deviceID == "" {
		// This should never happen if the middleware is applied correctly
		return nil, errors.New("could not retrieve device identifier")
	}

	ipAddr, ok := ctx.Value(middlewares.IPKey).(string)
	if !ok || ipAddr == "" {
		return nil, errors.New("could not retrieve ip address")
	}

	userAgent, ok := ctx.Value(middlewares.UserAgentKey).(string)
	if !ok || userAgent == "" {
		return nil, errors.New("could not retrieve user agent")
	}

	accessToken, refreshToken, jti, err := utils.GenerateToken(
		existingUser.GetId(),
		deviceID,
		as.JWTSecret,
		as.RefreshTokenTTL,
		as.AccessTokenTTL,
	)

	if err != nil {
		slog.Error("Failed to generate Token", "error", err)
		return nil, fmt.Errorf("failed to generate token :%w", err)
	}

	session := &repositories.Session{
		JTI:       jti,
		IPAddress: ipAddr,
		UserAgent: userAgent,
		LastSeen:  time.Now(),
	}

	// Clean up any existing session for this device (ensures single session per device)
	if err := as.tokenRepo.DeleteSession(ctx, existingUser.GetId(), deviceID); err != nil {
		slog.Debug("No existing session to clean up", "user_id", existingUser.GetId(), "fingerprint", deviceID)
	}

	// Store new refresh token
	if err := as.tokenRepo.StoreSessionInfo(ctx, existingUser.GetId(), deviceID, session, as.RefreshTokenTTL); err != nil {
		slog.Error("Failed to store refresh token", "error", err)
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	slog.Info("User logged in successfully", "user_id", existingUser.ID.Hex(), "fingerprint", deviceID)

	return &types.LoginResponse{
		User: &types.UserResponse{
			ID:          existingUser.GetId(),
			Email:       existingUser.Email,
			Name:        existingUser.Name,
			IsActive:    existingUser.IsActive,
			Role:        existingUser.Role,
			LastLoginAt: existingUser.LastLoginAt,
			CreatedAt:   existingUser.CreatedAt,
			UpdatedAt:   existingUser.UpdatedAt,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil

}

func (as *AuthService) Logout(ctx context.Context, refreshToken string) error {
	// 1. Validate and parse the refresh token
	claims, err := utils.ValidateToken(refreshToken, as.JWTSecret)
	if err != nil {
		return fmt.Errorf("invalid refresh token: %w", err)
	}

	// Delete the refresh token from Redis using userID and device fingerprint
	if err := as.tokenRepo.DeleteSession(ctx, claims.UserId, claims.DeviceId); err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}

	slog.Info("User logged out successfully", "user_id", claims.UserId, "session_id", claims.SessionId)
	return nil
}

func (as *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {

	// 1. Validate the incoming refresh token and extract claims
	claims, err := utils.ValidateToken(refreshToken, as.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// 2. Check if refresh token exists in Redis and matches
	storedJti, err := as.tokenRepo.GetSessionJTI(ctx, claims.UserId, claims.DeviceId)
	if err != nil {
		return nil, fmt.Errorf("refresh token not found in Redis: %w", err)
	}

	if storedJti != claims.SessionId {
		// Token mismatch might indicate token reuse attack - delete all sessions for security
		slog.Warn("Refresh token mismatch detected", "user_id", claims.UserId, "session_id", claims.SessionId)
		_ = as.tokenRepo.DeleteAllSessionsForUser(ctx, claims.UserId)
		return nil, fmt.Errorf("refresh token mismatch - possible security breach")
	}

	// 3. Fetch the user
	user, err := as.authRepo.FindByID(ctx, claims.UserId)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive {
		// Delete all tokens for inactive user
		_ = as.tokenRepo.DeleteAllSessionsForUser(ctx, claims.UserId)
		return nil, fmt.Errorf("user account is deactivated")
	}

	newAccessToken, newRefreshToken, jti, err := utils.GenerateToken(
		user.GetId(),
		claims.SessionId, // Keep same session ID (device fingerprint)
		as.JWTSecret,
		as.RefreshTokenTTL,
		as.AccessTokenTTL,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to generate new tokens: %w", err)
	}
	ipAddr, ok := ctx.Value(middlewares.IPKey).(string)
	if !ok || ipAddr == "" {
		return nil, errors.New("could not retrieve ip address")
	}

	userAgent, ok := ctx.Value(middlewares.UserAgentKey).(string)
	if !ok || userAgent == "" {
		return nil, errors.New("could not retrieve user agent")
	}

	session := &repositories.Session{
		JTI:       jti,
		IPAddress: ipAddr,
		UserAgent: userAgent,
		LastSeen:  time.Now(),
	}

	if err := as.tokenRepo.StoreSessionInfo(ctx, user.GetId(), claims.DeviceId, session, as.RefreshTokenTTL); err != nil {
		return nil, fmt.Errorf("failed to store new refresh token: %w", err)
	}

	slog.Info("Token refreshed successfully", "user_id", user.GetId(), "session_id", claims.SessionId)

	// Return tokens to the client
	return &types.TokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// LogoutAllDevices logs out user from all devices
func (as *AuthService) LogoutAllDevices(ctx context.Context, userID string) error {
	if err := as.tokenRepo.DeleteAllSessionsForUser(ctx, userID); err != nil {
		return fmt.Errorf("failed to logout from all devices: %w", err)
	}
	slog.Info("User logged out from all devices", "user_id", userID)
	return nil
}
