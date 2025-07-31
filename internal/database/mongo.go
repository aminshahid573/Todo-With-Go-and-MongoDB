package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoDB struct {
	Client   *mongo.Client
	Database *mongo.Database
}
type Config struct {
	URI     string
	Name    string
	Timeout string
}

func New(cfg *Config) (*MongoDB, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if cfg.URI == "" {
		return nil, fmt.Errorf("URI cannot be empty")
	}

	if cfg.Name == "" {
		return nil, fmt.Errorf("database name cannot be empty")
	}

	timeout, err := time.ParseDuration(cfg.Timeout)
	if err != nil {
		return nil, fmt.Errorf("invalid timeout :%w", err)
	}

	clientOption := options.Client().ApplyURI(cfg.URI)

	clientOption.SetMaxPoolSize(50)
	clientOption.SetMinPoolSize(5)
	clientOption.SetMaxConnIdleTime(30 * time.Second)

	client, err := mongo.Connect(clientOption)
	if err != nil {
		return nil, fmt.Errorf("failed to connect mongoDB :%w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping mongoDB :%w", err)
	}

	slog.Info("Successfully connected to MongoDb", "database", cfg.Name)

	return &MongoDB{
		Client:   client,
		Database: client.Database(cfg.Name),
	}, nil
}

func (m *MongoDB) Close(ctx context.Context) error {
	if m.Client != nil {
		return m.Client.Disconnect(ctx)
	}
	return nil
}

func (m *MongoDB) Collection(name string) *mongo.Collection {
	return m.Database.Collection(name)
}

func (m *MongoDB) Health(ctx context.Context) error {
	return m.Client.Ping(ctx, nil)
}
