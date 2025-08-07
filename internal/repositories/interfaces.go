package repositories

import (
	"context"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Session struct {
	JTI       string    `redis:"jti"`
	IPAddress string    `redis:"ipAddress"`
	UserAgent string    `redis:"userAgent"`
	LastSeen  time.Time `redis:"lastSeen"`
}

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
	StoreSessionInfo(ctx context.Context, userID, deviceID string, session *Session, expiration time.Duration) error
	GetSessionJTI(ctx context.Context, userID, deviceID string) (string, error)
	DeleteSession(ctx context.Context, userID, deviceID string) error
	FindAllSessionsByUserID(ctx context.Context, userID string) ([]map[string]string, error)
	DeleteAllSessionsForUser(ctx context.Context, userID string) error
}

//todo interface

type TodoRepository interface {
	Create(ctx context.Context, todo *models.TodoModel) error
	GetTodos(ctx context.Context, filters types.TodoFilter) (*types.GetTodosAggregatedResult, error)
	FindById(ctx context.Context, id string) (*models.TodoModel, error)
	DeleteById(ctx context.Context, id string) error
	UpdateByID(ctx context.Context, id string, updateData *types.CreateTodoRequest) error
	MarkAsCompleted(ctx context.Context, id string) error
	MarkAsInCompleted(ctx context.Context, id string) error
}
