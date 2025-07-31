package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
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

	accessToken, refreshToken, err := utils.GenerateToken(existingUser.GetId(), existingUser.Email, as.JWTSecret, as.RefreshTokenTTL, as.AccessTokenTTL)

	if err != nil {
		slog.Error("Failed to generate Token", "error", err)
		return nil, fmt.Errorf("failed to generate token :%w", err)
	}

	err = as.tokenRepo.Store(ctx, existingUser.ID, refreshToken, as.RefreshTokenTTL)
	if err != nil {
		return nil, err
	}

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
	err := as.tokenRepo.Delete(ctx, refreshToken)
	return err
}

func (as *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*types.TokenResponse, error) {
	_, err := utils.ValidateToken(refreshToken, as.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	userID, err := as.tokenRepo.GetUserIDByToken(ctx, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token not found or expired: %w", err)
	}

	user, err := as.authRepo.FindByID(ctx, userID) // Use ID lookup (faster)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("user account is deactivated")
	}
	newAccessToken, newRefreshToken, err := utils.GenerateToken(
		user.GetId(),
		user.Email,
		as.JWTSecret,
		as.RefreshTokenTTL,
		as.AccessTokenTTL,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to generate new tokens: %w", err)
	}

	err = as.tokenRepo.Store(ctx, user.ID, newRefreshToken, as.RefreshTokenTTL)

	if err != nil {
		return nil, fmt.Errorf("failed to store new refresh token: %w", err)
	}

	return &types.TokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
