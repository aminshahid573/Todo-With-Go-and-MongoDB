package repositories

import (
	"context"
	"log/slog"

	"github.com/aminshahid573/todo-with-mongo/errors"
	"github.com/aminshahid573/todo-with-mongo/internal/database"
	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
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
	todo.PreSave()
	result, err := tr.collection.InsertOne(ctx, todo)
	if err != nil {
		return errors.InternalError("failed to create todo", err)
	}

	oid, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		slog.Error("Failed to assert InsertedID as ObjectID", "inserted_id", result.InsertedID)
		// Optionally return an internal error here or handle silently
		return errors.InternalError("failed to assert InsertedID as ObjectID", nil)
	}
	todo.ID = oid

	slog.Info("todo created successfully",
		"inserted_id", result.InsertedID,
		"todo_id", todo.ID.Hex())
	return nil
}

func (tr *todoRepository) GetTodos(ctx context.Context, filters types.TodoFilter) (*types.GetTodosAggregatedResult, error) {

	var pipeline mongo.Pipeline

	matchStage := bson.D{
		{
			Key: "$match", Value: bson.D{
				{Key: "user_id", Value: filters.UserId},
			},
		},
	}

	pipeline = append(pipeline, matchStage)

	filterDoc := bson.D{}

	if filters.Completed != nil {
		filterDoc = append(filterDoc, bson.E{Key: "completed", Value: filters.Completed})
	}

	if filters.Priority != "" {
		filterDoc = append(filterDoc, bson.E{Key: "priority", Value: filters.Priority})
	}

	if filters.Tag != "" {
		filterDoc = append(filterDoc, bson.E{Key: "tags", Value: bson.D{{Key: "$in", Value: bson.A{filters.Tag}}}})
	}

	if len(filterDoc) > 0 {
		additionalMatch := bson.D{{Key: "$match", Value: filterDoc}}
		pipeline = append(pipeline, additionalMatch)
	}

	if filters.Search != "" {
		searchStage := bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "$or", Value: bson.A{
					bson.D{{Key: "title", Value: bson.D{
						{Key: "$regex", Value: filters.Search},
						{Key: "$options", Value: "i"},
					}}},
					bson.D{{Key: "content", Value: bson.D{
						{Key: "$regex", Value: filters.Search},
						{Key: "$options", Value: "i"},
					}}},
				}},
			}},
		}

		pipeline = append(pipeline, searchStage)
	}

	sortFields := bson.D{}

	sortFields = append(sortFields, bson.E{Key: "completed", Value: 1})
	if filters.SortBy != "" {
		sortOrder := 1
		if filters.SortOrder == "desc" {
			sortOrder = -1
		}

		switch filters.SortBy {
		case "title", "created_at", "updated_at", "due_date":
			sortFields = append(sortFields, bson.E{Key: filters.SortBy, Value: sortOrder})
		default:
			sortFields = append(sortFields, bson.E{Key: "created_at", Value: sortOrder})
		}
	} else {
		sortFields = append(sortFields, bson.E{Key: "created_at", Value: -1})
	}

	sortStage := bson.D{{Key: "$sort", Value: sortFields}}
	pipeline = append(pipeline, sortStage)

	skipStage := bson.D{{Key: "$skip", Value: (filters.Page - 1) * filters.Limit}}
	limitStage := bson.D{{Key: "$limit", Value: filters.Limit}}
	countStage := bson.D{{Key: "$count", Value: "total"}}

	facetStage := bson.D{
		{Key: "$facet", Value: bson.D{
			{Key: "data", Value: bson.A{
				skipStage,
				limitStage,
			}},
			{
				Key: "totalCount", Value: bson.A{
					countStage,
				},
			},
		}},
	}
	pipeline = append(pipeline, facetStage)

	cursor, err := tr.collection.Aggregate(ctx, pipeline)

	if err != nil {
		return nil, errors.InternalError("aggregation failed", err)
	}
	defer cursor.Close(ctx)

	var raw types.FacetRawResult
	if cursor.Next(ctx) {
		if err := cursor.Decode(&raw); err != nil {
			return nil, errors.InternalError("failed to decode aggregation result", err)
		}
	}

	result := &types.GetTodosAggregatedResult{
		Data:       raw.Data,
		TotalCount: 0,
	}
	if len(raw.TotalCount) > 0 {
		result.TotalCount = raw.TotalCount[0].Total
	}

	return result, nil
}

func (tr *todoRepository) FindById(ctx context.Context, id string) (*models.TodoModel, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.BadRequest("Invalid Todo ID", err)
	}

	var todo models.TodoModel
	if err := tr.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&todo); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.NotFound("Todo not found", err).WithDetails(map[string]interface{}{
				"id": id,
			})
		}
		return nil, errors.InternalError("failed to find todo", err)
	}

	return &todo, nil
}

func (tr *todoRepository) DeleteById(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("invalid todo ID", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	result, err := tr.collection.DeleteOne(ctx, bson.D{{Key: "_id", Value: oid}})
	if err != nil {
		return errors.InternalError("failed to delete todo", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	if result.DeletedCount == 0 {
		return errors.NotFound("todo not found", nil).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	return nil
}

func (tr *todoRepository) UpdateByID(ctx context.Context, id string, updateData *types.CreateTodoRequest) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("invalid todo ID", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	updateDataMap := bson.M{}
	if updateData.Title != "" {
		updateDataMap["title"] = updateData.Title
	}
	if updateData.Content != "" {
		updateDataMap["content"] = updateData.Content
	}
	if updateData.DueDate != nil {
		updateDataMap["due_date"] = updateData.DueDate
	}
	if len(updateData.Tags) > 0 {
		updateDataMap["tags"] = updateData.Tags
	}

	err = tr.collection.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": updateDataMap}).Err()
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.NotFound("todo not found", nil).WithDetails(map[string]interface{}{
				"id": id,
			})
		}
		return errors.InternalError("failed to update todo", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	return nil
}

func (tr *todoRepository) MarkAsCompleted(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("invalid todo ID", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	result, err := tr.collection.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": bson.M{"completed": true}})
	if err != nil {
		return errors.InternalError("failed to mark todo as completed", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	if result.MatchedCount == 0 {
		return errors.NotFound("todo not found", nil).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	return nil
}

func (tr *todoRepository) MarkAsInCompleted(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("invalid todo ID", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	result, err := tr.collection.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": bson.M{"completed": false}})
	if err != nil {
		return errors.InternalError("failed to mark todo as incompleted", err).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	if result.MatchedCount == 0 {
		return errors.NotFound("todo not found", nil).WithDetails(map[string]interface{}{
			"id": id,
		})
	}

	return nil
}
