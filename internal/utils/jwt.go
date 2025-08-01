package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserId    string `json:"user_id"`
	SessionId string `json:"session_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userId, sessionID string, jwtSecret string, refreshTokenTTL, accessTokenTTL time.Duration) (accessToken string, refreshToken string, err error) {
	now := time.Now()
	accessClaims := &Claims{
		UserId:    userId,
		SessionId: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "todo-app",
			Subject:   userId,
		},
	}
	accessTokenSigned := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = accessTokenSigned.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", "", fmt.Errorf("failed to create access token: %w", err)
	}

	refreshClaims := &Claims{
		UserId:    userId,
		SessionId: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(refreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "todo-app",
			Subject:   userId,
		},
	}

	refreshTokenSigned := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err = refreshTokenSigned.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", "", fmt.Errorf("failed to create access refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

func ValidateToken(tokenString, jwtSecret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	return claims, nil
}
