package services

import (
	"context"
	"math"
	"time"

	"github.com/aminshahid573/todo-with-mongo/errors"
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
		return nil, errors.Unauthorized("Invalid user ID in context", nil)
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	todo := models.TodoModel{
		UserId:    oid,
		Title:     req.Title,
		Content:   req.Content,
		Priority:  req.Priority,
		DueDate:   req.DueDate,
		Tags:      req.Tags,
		Completed: false,
	}

	err = ts.todoRepo.Create(ctx, &todo)

	return &todo, err

}

func (ts *TodoService) GetTodos(ctx context.Context, filters types.TodoFilter) (*types.TodoPaginatedResponse, error) {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return nil, errors.Unauthorized("Invalid user ID in context", nil)
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	filters.UserId = oid

	rawAggregatedTodo, err := ts.todoRepo.GetTodos(ctx, filters)
	if err != nil {
		return nil, err
	}

	totolaDocs := int(rawAggregatedTodo.TotalCount)
	totalPages := int(math.Ceil(float64(totolaDocs) / float64(filters.Limit)))
	hasPrev := filters.Page > 1
	hasNext := filters.Page < totalPages

	response := &types.TodoPaginatedResponse{
		Todos:      rawAggregatedTodo.Data,
		Page:       filters.Page,
		Limit:      filters.Limit,
		Total:      int64(totolaDocs),
		TotalPages: totalPages,
		HasNext:    filters.Page < totalPages,
		HasPrev:    filters.Page > 1,
		Timestamp:  time.Now(),
	}

	if hasNext {
		nextPage := filters.Page + 1
		response.NextPage = &nextPage

	}
	if hasPrev {
		prevPage := filters.Page - 1
		response.PrevPage = &prevPage
	}

	return response, nil

}

func (ts *TodoService) GetTodoByID(ctx context.Context, id string) (*models.TodoModel, error) {
	todo, err := ts.todoRepo.FindById(ctx, id)

	return todo, err
}

func (ts *TodoService) DeleteTodoByID(ctx context.Context, id string) error {
	err := ts.todoRepo.DeleteById(ctx, id)

	return err
}

func (ts *TodoService) UpdateTodoByID(ctx context.Context, id string, req *types.CreateTodoRequest) error {

	err := ts.todoRepo.UpdateByID(ctx, id, req)

	return err
}

func (ts *TodoService) MarkTodoAsCompleted(ctx context.Context, id string) error {
	err := ts.todoRepo.MarkAsCompleted(ctx, id)
	return err
}

func (ts *TodoService) MarkTodoAsInCompleted(ctx context.Context, id string) error {
	err := ts.todoRepo.MarkAsInCompleted(ctx, id)
	return err
}
