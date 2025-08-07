package repositories

import (
	"context"

	"github.com/aminshahid573/todo-with-mongo/errors"
	"github.com/aminshahid573/todo-with-mongo/internal/database"
	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type userRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *database.MongoDB) UserRepository {
	return &userRepository{
		collection: db.Collection("users"),
	}
}

func (ur *userRepository) FindByID(ctx context.Context, userId bson.ObjectID) (*models.UserModel, error) {
	var user models.UserModel

	err := ur.collection.FindOne(ctx, bson.D{{Key: "_id", Value: userId}}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.NotFound("User not found", err)
		}
		return nil, errors.InternalError("Failed to find user", err).WithDetails(map[string]interface{}{
			"id":    userId.Hex(),
			"error": err.Error(),
		})
	}

	return &user, nil
}

func (ur *userRepository) UpdateByID(ctx context.Context, id bson.ObjectID, update bson.M) error {
	result, err := ur.collection.UpdateByID(ctx, id, update)
	if err != nil {
		return errors.InternalError("Failed to update user", err).WithDetails(map[string]interface{}{
			"id":     id,
			"update": update,
		})
	}

	if result.MatchedCount == 0 {
		return errors.NotFound("User not found", nil).WithDetails(map[string]interface{}{
			"id": id,
		})
	}
	return nil
}
func (ur *userRepository) Delete(ctx context.Context, filter interface{}) error {
	res, err := ur.collection.DeleteOne(ctx, filter)
	if err != nil {
		// Internal error (e.g., database connection failure)
		return errors.InternalError("failed to delete user", err)
	}

	if res.DeletedCount == 0 {
		// No document matched the filter — treat as Not Found
		return errors.NotFound("no data found for the given filter", nil)
	}

	return nil
}
