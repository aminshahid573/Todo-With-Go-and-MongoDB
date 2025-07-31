package services

import (
	"context"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
)

type UserService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (us *UserService) GetCurrentUser(ctx context.Context, userId string) (*models.UserModel, error) {

}
