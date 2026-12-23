package database

import (
	"CA_Portal_backend/config"
	"context"
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client    *mongo.Client
	connected bool
	mu        sync.Mutex
)

func initLocked() error {
	if connected && client != nil {
		return nil
	}
	uri := config.Config("MONGO_URI")
	if uri == "" {
		return fmt.Errorf("MONGO_URI is not set")
	}

	clientOptions := options.Client().
		ApplyURI(uri).
		SetServerSelectionTimeout(10 * time.Second).
		SetConnectTimeout(10 * time.Second).
		SetMaxPoolSize(10)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return err
	}
	if err = c.Ping(ctx, nil); err != nil {
		_ = c.Disconnect(context.Background())
		return err
	}
	dbName := config.Config("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "ca_portal"
	}
	// Database constraints also prevent duplicate accounts from concurrent requests.
	indexes := []mongo.IndexModel{}
	for _, field := range []string{"username", "email", "phoneNumber"} {
		indexes = append(indexes, mongo.IndexModel{
			Keys:    bson.D{{Key: field, Value: 1}},
			Options: options.Index().SetUnique(true).SetName("unique_" + field),
		})
	}
	if _, err = c.Database(dbName).Collection("users").Indexes().CreateMany(ctx, indexes); err != nil {
		_ = c.Disconnect(context.Background())
		return fmt.Errorf("create user uniqueness indexes (check existing duplicate accounts): %w", err)
	}

	client = c
	connected = true
	fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")
	return nil
}

func Init() error {
	mu.Lock()
	defer mu.Unlock()
	return initLocked()
}

func Connect() (*mongo.Database, error) {
	mu.Lock()
	if !connected || client == nil {
		if err := initLocked(); err != nil {
			mu.Unlock()
			return nil, err
		}
	}
	c := client
	mu.Unlock()

	dbName := config.Config("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "ca_portal"
	}
	return c.Database(dbName), nil
}

func Disconnect() error {
	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		return nil
	}
	if err := client.Disconnect(context.Background()); err != nil {
		return err
	}
	client = nil
	connected = false
	fmt.Println("Database disconnected")
	return nil
}
