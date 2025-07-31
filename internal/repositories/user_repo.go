package repositories

import (
	"context"
	"fmt"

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
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func (ur *userRepository) UpdateByID(ctx context.Context, id bson.ObjectID, update bson.M) error {
	_, err := ur.collection.UpdateByID(ctx, id, update)

	return err
}
func (ur *userRepository) Delete(ctx context.Context, filter interface{}) error {
	res, err := ur.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		return fmt.Errorf("no data found")
	}

	return nil
}
