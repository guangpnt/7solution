package db

import (
	"7solution/internal/database/collection"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// var MONGO_URI string = "mongodb://root:password@localhost:27017"

type mongoDB struct {
	client *mongo.Client
}

func NewDB() *mongoDB {
	return &mongoDB{}
}

func (db *mongoDB) Init(ctx context.Context) error {
	uri := os.Getenv("MONGO_URI")

	client, err := connect(ctx, uri)
	if err != nil {
		return fmt.Errorf("mongo connect: %w", err)
	}
	log.Println("MongoDB connected successfully")

	database := client.Database("7solution")
	if err := initCollection(ctx, database); err != nil {
		client.Disconnect(ctx)
		return fmt.Errorf("init db: %w", err)
	}
	log.Println("Database initialized successfully")

	InitCoreDB(CoreDB{
		User: collection.NewUser(database.Collection("users")),
	})
	db.client = client

	return nil
}

func (db *mongoDB) Close(ctx context.Context) error {
	if db != nil && db.client != nil {
		return db.client.Disconnect(ctx)
	}
	return nil
}

func connect(ctx context.Context, uri string) (*mongo.Client, error) {
	opts := options.Client().ApplyURI(uri)
	ctx2, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx2, opts)
	if err != nil {
		return nil, err
	}

	if err = client.Ping(ctx2, nil); err != nil {
		client.Disconnect(ctx)
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	return client, nil
}

func initCollection(ctx context.Context, db *mongo.Database) error {
	err := db.CreateCollection(ctx, "users")
	if err != nil && !strings.Contains(err.Error(), "NamespaceExists") {
		return err
	}

	collection := db.Collection("users")
	index := mongo.IndexModel{
		Keys: bson.D{
			{Key: "email", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}

	_, err = collection.Indexes().CreateOne(ctx, index)
	if err != nil {
		return err
	}

	return nil
}
