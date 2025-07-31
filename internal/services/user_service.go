package services

import (
	"context"
	"fmt"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (us *UserService) GetCurrentUser(ctx context.Context) (*models.UserModel, error) {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return nil, fmt.Errorf("inavlid userid")
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("inavlid userid")
	}

	user, err := us.userRepo.FindByID(ctx, oid)

	return user, err
}

func (us *UserService) ChangeName(ctx context.Context, req *types.ChangeNameRequest) error {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return fmt.Errorf("inavlid userid")
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return fmt.Errorf("inavlid userid")
	}

	update := bson.M{"$set": bson.M{"name": req.NewName}}

	err = us.userRepo.UpdateByID(ctx, oid, update)
	if err != nil {
		return fmt.Errorf("failed to change name")
	}

	return nil
}
