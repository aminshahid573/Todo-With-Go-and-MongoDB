package repositories

import (
	"context"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AuthRepository interface {
	Create(ctx context.Context, user *models.UserModel) error
	FindByEmail(ctx context.Context, email string) (*models.UserModel, error)
	FindByID(ctx context.Context, userId string) (*models.UserModel, error)
	UpdateLastLogin(ctx context.Context, id bson.ObjectID) error
}

type UserRepository interface {
	FindByID(ctx context.Context, userId bson.ObjectID) (*models.UserModel, error)
	UpdateByID(ctx context.Context, id bson.ObjectID, update bson.M) error
	Delete(ctx context.Context, filter interface{}) error
}

type TokenRepository interface {
	StoreRefreshToken(ctx context.Context, deviceFingerprint, userID, token string, ttlSeconds int) error
	GetRefreshToken(ctx context.Context, userID, deviceFingerprint string) (string, error)
	DeleteRefreshToken(ctx context.Context, userID, deviceFingerprint string) error
	DeleteAllRefreshTokensForUser(ctx context.Context, userID string) error
}
