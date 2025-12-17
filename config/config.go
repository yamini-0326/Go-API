package config

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	m "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}
}

var Client *m.Client

func init() {
	LoadEnv()
	var err error
	Client, err = ConnectMongoDB()
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
}

func ConnectMongoDB() (*m.Client, error) { // Return both client AND error
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		return nil, errors.New("MONGODB_URI is not set in the environment variables")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := m.Connect(clientOptions)
	if err != nil {
		return nil, err // Return nil client and the error
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err // Return nil client and the error
	}
	fmt.Println("Connected to MongoDB and pinged successfully")
	return client, nil // Return the client and nil error (success)
}

func GetCollection(client *m.Client, collectionName string) *m.Collection {
	collection := client.Database(os.Getenv("DATABASE_NAME")).Collection(collectionName)
	return collection
}
