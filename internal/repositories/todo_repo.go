package repositories

import (
	"context"
	"log/slog"

	"github.com/aminshahid573/todo-with-mongo/internal/database"
	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type todoRepository struct {
	collection *mongo.Collection
}

func NewTodoRepository(db *database.MongoDB) TodoRepository {
	return &todoRepository{
		collection: db.Collection("todos"),
	}
}

func (tr *todoRepository) Create(ctx context.Context, todo *models.TodoModel) error {
	result, err := tr.collection.InsertOne(ctx, todo)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		todo.ID = oid
	} else {
		slog.Error("Failed to Assert type")
	}
	slog.Info("todo created successfully",
		"inserted_id", result.InsertedID,
		"todo_id", todo.ID.Hex())
	return nil
}
