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

type TodoService struct {
	todoRepo repositories.TodoRepository
}

func NewTodoService(todoRepo repositories.TodoRepository) *TodoService {
	return &TodoService{
		todoRepo: todoRepo,
	}
}

func (ts *TodoService) CreateTodo(ctx context.Context, req *types.CreateTodoRequest) (*models.TodoModel, error) {

	userId, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return nil, fmt.Errorf("inavlid userid")
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("inavlid userid")
	}

	todo := models.TodoModel{
		UserId:    oid,
		Title:     req.Title,
		Content:   req.Content,
		Priority:  req.Priority,
		DueDate:   &req.DueDate,
		Tags:      req.Tags,
		Completed: false,
	}

	err = ts.todoRepo.Create(ctx, &todo)

	if err != nil {
		return nil, fmt.Errorf("failed to create todo :%w", err)
	}

	return &todo, nil

}
