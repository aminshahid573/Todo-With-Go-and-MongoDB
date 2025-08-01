package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database"
	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type authRepository struct {
	collection *mongo.Collection
}

func NewAuthRepository(db *database.MongoDB) AuthRepository {
	return &authRepository{
		collection: db.Collection("users"),
	}
}

var ErrUserNotFound = errors.New("user not found")

func (ar *authRepository) Create(ctx context.Context, user *models.UserModel) error {
	user.PreSave()

	result, err := ar.collection.InsertOne(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		user.ID = oid
	} else {
		slog.Error("Failed to Assert type")
	}

	slog.Info("User created successfully",
		"inserted_id", result.InsertedID,
		"user_id", user.ID.Hex())
	return nil
}

func (ar *authRepository) FindByEmail(ctx context.Context, email string) (*models.UserModel, error) {
	var user models.UserModel
	err := ar.collection.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

func (ar *authRepository) FindByID(ctx context.Context, userId string) (*models.UserModel, error) {

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("inavlid userid : %w", err)
	}

	var user models.UserModel
	err = ar.collection.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found %w", err)
		}
		return nil, err
	}

	return &user, nil

}

func (ar *authRepository) UpdateLastLogin(ctx context.Context, id bson.ObjectID) error {
	now := time.Now()
	filter := bson.D{{Key: "_id", Value: id}}
	update := bson.D{
		{Key: "$set",
			Value: bson.D{
				{Key: "last_login_at", Value: now},
				{Key: "updated_at", Value: now},
			},
		},
	}

	_, err := ar.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	return nil
}
