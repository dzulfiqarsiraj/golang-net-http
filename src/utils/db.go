package utils

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// DB = variabel global yang bisa diakses dari package lain (misal controller)
var DB *mongo.Database
var Client *mongo.Client

func ConnectDb() {
	// 1. Muat file .env (untuk ambil MONGODB_URI)
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Fatal("Error loading .env file")
		}
	}

	// 2. Ambil URI dari environment variable
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Fatal("MONGODB_URI is not set in .env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error

	// 3. Buat koneksi ke MongoDB
	Client, err = mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}

	if err := Client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	// 5. Pilih database
	DB = Client.Database("golang_net_http")

	fmt.Println("You successfully connected to MongoDB!")
}

func EnsureIndexes(db *mongo.Database) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// USERS
	_, err := db.Collection("users").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "username", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("users_unique_username"),
		},
		{
			Keys: bson.D{
				{Key: "email", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("users_unique_email"),
		},
	})

	if err != nil {
		return err
	}
	return nil
}
