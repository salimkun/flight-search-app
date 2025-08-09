package main

import (
	"context"
	"flight-search-app/main-service/handlers"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	redisAddr := os.Getenv("REDIS_URL")
	if redisAddr == "" {
		redisAddr = "redis:6379"
	}
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test Redis connection
	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}

	// Set up routes
	app.Post("/search", handlers.InitiateFlightSearch(redisClient))
	app.Get("/results", handlers.StreamFlightResults(redisClient))

	app.Post("/api/search", handlers.FlightSearchHandler)

	// Start the server
	log.Fatal(app.Listen(":3030"))
}
