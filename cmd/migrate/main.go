package main

import (
	"context"
	"log"
	"time"
	"github.com/joho/godotenv"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	_ = godotenv.Load()
	cfg := config.MustLoad()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(cfg.MongoURI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatalf("connect error: %v", err)
	}
	defer client.Disconnect(ctx)

	db := client.Database(cfg.MongoDB)
	companies := db.Collection("companies")

	_, err = companies.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "registration_number", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("registration_number_unique"),
	})
	if err != nil {
		log.Fatalf("index create error: %v", err)
	}
	log.Println("migration complete")
	time.Sleep(500 * time.Millisecond)
}
