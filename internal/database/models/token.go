package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type TokenModel struct {
	UserId           bson.ObjectID `bson:"user_id" json:"user_id"`
	RefreshTokenHash string        `bson:"refresh_token_hash" json:"refresh_token_hash"`
	ExpiresAt        time.Time     `bson:"expires_at" json:"expires_at"`
}
