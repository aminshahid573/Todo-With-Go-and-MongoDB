package utils

import (
	"fmt"
	"time"

	"github.com/aminshahid573/todo-with-mongo/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserId    string `json:"user_id"`
	DeviceId  string `json:"device_id"`
	SessionId string `json:"session_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userId, deviceID string, jwtSecret string, refreshTokenTTL, accessTokenTTL time.Duration) (accessToken, refreshToken, jti string, err error) {
	now := time.Now()
	jti = uuid.NewString()
	accessClaims := &Claims{
		UserId:    userId,
		DeviceId:  deviceID,
		SessionId: jti,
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
		return "", "", "", errors.InternalError("failed to create access token", err)
	}

	refreshClaims := &Claims{
		UserId:    userId,
		DeviceId:  deviceID,
		SessionId: jti,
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
		return "", "", "", errors.InternalError("failed to create refresh token", err)
	}

	return accessToken, refreshToken, jti, nil
}

func ValidateToken(tokenString, jwtSecret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, errors.Unauthorized("invalid token", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.Unauthorized("invalid token claims", nil)
	}
	return claims, nil
}

//the doc is old so i dont underatnd , so i'll implement this later

// func handleJWTErrors(err error) *errors.AppError {
// 	var ve *jwt.ValidationError
// 	if stderrors.As(err, &ve) {
// 		if ve.Errors&jwt.ValidationErrorMalformed != 0 {
// 			return errors.Unauthorized("Malformed token", err)
// 		} else if ve.Errors&jwt.ValidationErrorExpired != 0 {
// 			return errors.Unauthorized("Token has expired", err)
// 		} else if ve.Errors&jwt.ValidationErrorSignatureInvalid != 0 {
// 			return errors.Unauthorized("Invalid token signature", err)
// 		}
// 		return errors.Unauthorized("Invalid token", err)
// 	}
// }
