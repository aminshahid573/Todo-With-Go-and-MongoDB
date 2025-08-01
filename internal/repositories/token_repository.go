package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisTokenRepository struct {
	client *redis.Client
}

func NewTokenRepository(rdb *redis.Client) TokenRepository {
	return &redisTokenRepository{
		client: rdb,
	}
}

func (r *redisTokenRepository) StoreRefreshToken(ctx context.Context, deviceFingerprint, userID, token string, ttlSeconds int) error {

	key := fmt.Sprintf("refresh_token:%s:%s", userID, deviceFingerprint)
	err := r.client.Set(ctx, key, token, time.Duration(ttlSeconds)*time.Second).Err()
	return err
}

func (r *redisTokenRepository) GetRefreshToken(ctx context.Context, userID, deviceFingerprint string) (string, error) {
	key := fmt.Sprintf("refresh_token:%s:%s", userID, deviceFingerprint)
	return r.client.Get(ctx, key).Result()
}

func (r *redisTokenRepository) DeleteRefreshToken(ctx context.Context, userID, deviceFingerprint string) error {
	key := fmt.Sprintf("refresh_token:%s:%s", userID, deviceFingerprint)
	return r.client.Del(ctx, key).Err()
}

func (r *redisTokenRepository) DeleteAllRefreshTokensForUser(ctx context.Context, userID string) error {
	pattern := fmt.Sprintf("refresh_token:%s:*", userID)
	iter := r.client.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		if err := r.client.Del(ctx, iter.Val()).Err(); err != nil {
			return fmt.Errorf("failed to delete token %s: %w", iter.Val(), err)
		}
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("iteration error: %w", err)
	}

	return nil
}
