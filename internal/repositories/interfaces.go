package repositories

import (
	"context"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AuthRepository interface {
	Create(ctx context.Context, user *models.UserModel) error
	FindByEmail(ctx context.Context, email string) (*models.UserModel, error)
	FindByID(ctx context.Context, userId bson.ObjectID) (*models.UserModel, error)
	UpdateLastLogin(ctx context.Context, id bson.ObjectID) error
}

type UserRepository interface {
	FindByID(ctx context.Context, userId bson.ObjectID) (*models.UserModel, error)
	UpdateByID(ctx context.Context, id bson.ObjectID, update bson.M) error
	Delete(ctx context.Context, filter interface{}) error
}

type TokenRepository interface {
	Store(ctx context.Context, userID bson.ObjectID, refreshToken string, refreshTokenTTL time.Duration) error
	Delete(ctx context.Context, refreshToken string) error
	GetUserIDByToken(ctx context.Context, refreshToken string) (bson.ObjectID, error)
	EnsureIndexes(ctx context.Context) error
}
