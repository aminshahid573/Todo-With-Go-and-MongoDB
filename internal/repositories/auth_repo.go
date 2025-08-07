package repositories

import (
	"context"
	stderrors "errors"
	"log/slog"
	"time"

	"github.com/aminshahid573/todo-with-mongo/errors"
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

func (ar *authRepository) Create(ctx context.Context, user *models.UserModel) error {
	user.PreSave()

	result, err := ar.collection.InsertOne(ctx, user)
	if err != nil {
		var writeException mongo.WriteException
		if stderrors.As(err, &writeException) {
			for _, we := range writeException.WriteErrors {
				if we.Code == 11000 {
					return errors.Conflict("User with this email already exists", err)
				}
			}
		}
		return errors.InternalError("Failed to create user", err)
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
			return nil, errors.NotFound("User with this email does not exist", err)
		}
		return nil, errors.InternalError("Failed to find user by email", err)
	}

	return &user, nil
}

func (ar *authRepository) FindByID(ctx context.Context, userId string) (*models.UserModel, error) {

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, errors.BadRequest("Invalid user ID", err)
	}

	var user models.UserModel
	err = ar.collection.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.NotFound("user not found", err)
		}
		return nil, errors.InternalError("Failed to fetch user", err)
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
		return errors.InternalError("failed to update last login", err)
	}

	return nil
}
