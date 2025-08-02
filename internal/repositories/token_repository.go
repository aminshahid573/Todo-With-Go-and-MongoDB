package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisTokenRepository struct {
	client *redis.Client
}

func NewRedisTokenRepository(client *redis.Client) TokenRepository {
	return &redisTokenRepository{
		client: client,
	}
}

func (r *redisTokenRepository) buildKey(userID, deviceID string) string {
	return fmt.Sprintf("session:%s:%s", userID, deviceID)
}

func (r *redisTokenRepository) StoreSessionInfo(ctx context.Context, userID, deviceID string, session *Session, expiration time.Duration) error {
	key := r.buildKey(userID, deviceID)

	// Use a pipeline for efficiency (atomic operation)
	pipe := r.client.Pipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"jti":       session.JTI,
		"ipAddress": session.IPAddress,
		"userAgent": session.UserAgent,
		"lastSeen":  session.LastSeen.Format(time.RFC3339),
	})
	pipe.Expire(ctx, key, expiration)

	_, err := pipe.Exec(ctx)
	return err
}

func (r *redisTokenRepository) GetSessionJTI(ctx context.Context, userID, deviceID string) (string, error) {
	key := r.buildKey(userID, deviceID)
	jti, err := r.client.HGet(ctx, key, "jti").Result()
	if err == redis.Nil {
		return "", nil // Not found
	}
	return jti, err
}

func (r *redisTokenRepository) DeleteSession(ctx context.Context, userID, deviceID string) error {
	key := r.buildKey(userID, deviceID)
	return r.client.Del(ctx, key).Err()
}

func (r *redisTokenRepository) FindAllSessionsByUserID(ctx context.Context, userID string) ([]map[string]string, error) {
	pattern := fmt.Sprintf("session:%s:*", userID)
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	if len(keys) == 0 {
		return []map[string]string{}, nil
	}

	// Use a pipeline to fetch all hashes at once for performance
	pipe := r.client.Pipeline()
	cmds := make(map[string]*redis.MapStringStringCmd)
	for _, key := range keys {
		cmds[key] = pipe.HGetAll(ctx, key)
	}

	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, err
	}

	var sessions []map[string]string
	for key, cmd := range cmds {
		sessionData, err := cmd.Result()
		if err != nil {
			// Log this error but continue, one bad key shouldn't fail the whole request
			slog.Warn("Could not get session data for key", "key", key, "error", err)
			continue
		}
		// Add the deviceID from the key for context
		// key is "session:userID:deviceID"
		parts := strings.Split(key, ":")
		if len(parts) == 3 {
			sessionData["deviceId"] = parts[2]
		}
		sessions = append(sessions, sessionData)
	}

	return sessions, nil
}

func (r *redisTokenRepository) DeleteAllSessionsForUser(ctx context.Context, userID string) error {
	pattern := fmt.Sprintf("session:%s:*", userID)
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}
