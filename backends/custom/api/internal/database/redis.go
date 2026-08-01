package database

import (
	"context"
	"fmt"
	"log"

	"github.com/lumitransit/api/internal/config"
	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func ConnectRedis(cfg *config.Config) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisURL,
		Password: "", // No password set in our Docker compose
		DB:       0,  // Default DB
	})

	// Ping to verify connection
	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		log.Printf("Unable to connect to Redis: %v", err)
		return
	}

	fmt.Println("✅ Successfully connected to Redis Cache!")
	RedisClient = client
}
