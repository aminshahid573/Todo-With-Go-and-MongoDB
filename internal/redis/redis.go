package redis

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/config"
	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Client *redis.Client
	cfg    *config.Config
}

func New(cfg *config.Config) *RedisConfig {
	return &RedisConfig{
		cfg: cfg,
	}
}

func (rc *RedisConfig) InitRedis() error {
	var client *redis.Client

	if rc.cfg.Env == "production" {
		caCert, err := os.ReadFile("redis_ca.pem")

		if err != nil {
			return fmt.Errorf("failed to read CA cert :%w", err)
		}

		caCertPool := x509.NewCertPool()
		caCertPool.AppendCertsFromPEM(caCert)

		client = redis.NewClient(&redis.Options{
			Addr:     rc.cfg.RedisAddr,
			Username: rc.cfg.RedisUsername,
			Password: rc.cfg.RedisPassword,
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				RootCAs:    caCertPool,
			},
		})
	} else {
		client = redis.NewClient(&redis.Options{
			Addr: rc.cfg.RedisAddr,
		})
	}

	//check ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}

	rc.Client = client
	return nil
}

func (rc *RedisConfig) Close() error {
	if rc.Client != nil {
		return rc.Client.Close()
	}
	return nil
}

func (rc *RedisConfig) TestRedisConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	testKey := "health:check"
	testValue := "ok"

	// Test SET
	if err := rc.Client.Set(ctx, testKey, testValue, time.Minute).Err(); err != nil {
		return err
	}

	// Test GET
	val, err := rc.Client.Get(ctx, testKey).Result()
	if err != nil {
		return err
	}

	if val != testValue {
		return fmt.Errorf("unexpected value: got %s, want %s", val, testValue)
	}

	// Cleanup
	rc.Client.Del(ctx, testKey)

	slog.Info("Redis connection test passed")
	return nil

}
