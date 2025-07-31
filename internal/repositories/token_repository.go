package repositories

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database"
	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type mongoTokenRepository struct {
	collection *mongo.Collection
}

func NewMongoTokenRepository(db *database.MongoDB) TokenRepository {
	return &mongoTokenRepository{
		collection: db.Collection("refresh_tokens"),
	}
}

// hashToken generates a SHA256 hash of the token.
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (tr *mongoTokenRepository) Store(ctx context.Context, userID bson.ObjectID, refreshToken string, refreshTokenTTL time.Duration) error {
	hash := hashToken(refreshToken)

	token := &models.TokenModel{
		UserId:           userID,
		RefreshTokenHash: hash,
		ExpiresAt:        time.Now().Add(refreshTokenTTL),
	}
	_, err := tr.collection.ReplaceOne(
		ctx,
		bson.M{"user_id": userID},
		token,
		options.Replace().SetUpsert(true), // Chain method directly
	)
	return err
}

func (tr *mongoTokenRepository) Delete(ctx context.Context, refreshToken string) error {
	hash := hashToken(refreshToken)
	result, err := tr.collection.DeleteOne(ctx, bson.M{"refresh_token_hash": hash})
	if err != nil {
		return err
	}
	// Check if token actually existed
	if result.DeletedCount == 0 {
		return fmt.Errorf("refresh token not found or already deleted")
	}

	return nil
}

func (tr *mongoTokenRepository) GetUserIDByToken(ctx context.Context, refreshToken string) (bson.ObjectID, error) {
	hash := hashToken(refreshToken)

	var result struct {
		UserId bson.ObjectID `bson:"user_id"`
	}
	err := tr.collection.FindOne(ctx, bson.M{
		"refresh_token_hash": hash,
		"expires_at":         bson.M{"$gt": time.Now()},
	}).Decode(&result)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return bson.ObjectID{}, fmt.Errorf("token not found")
		}
		return bson.ObjectID{}, err
	}

	return result.UserId, nil
}

func (tr *mongoTokenRepository) EnsureIndexes(ctx context.Context) error {
	// TTL Index - MongoDB will auto-delete documents when expires_at is reached
	ttlIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "expires_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0), // 0 means use the field value
	}

	// Other useful indexes
	userIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}},
	}

	hashIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "refresh_token_hash", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	_, err := tr.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		ttlIndex,
		userIndex,
		hashIndex,
	})
	return err
}
