package handlers

import (
	"context"
	"fmt"
	"time"

	"flight-search-app/main-service/models"
	"flight-search-app/main-service/utils"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

var ctx = context.Background()

// Handler untuk POST /search
func InitiateFlightSearch(redisClient *redis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var request models.FlightSearchRequest
		if err := c.BodyParser(&request); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
		}

		err := redisClient.XAdd(ctx, &redis.XAddArgs{
			Stream: "flight_search_requests",
			Values: map[string]interface{}{
				"flight_number":  request.FlightNumber,
				"from":           request.From,
				"to":             request.To,
				"departure_time": request.DepartureTime,
				"arrival_time":   request.ArrivalTime,
			},
		}).Err()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to publish request"})
		}

		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "Search initiated"})
	}
}

// Handler untuk GET /results (SSE streaming)
func StreamFlightResults(redisClient *redis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")

		streamName := "flight_search_results"
		lastID := "0"

		for {
			results, err := redisClient.XRead(ctx, &redis.XReadArgs{
				Streams: []string{streamName, lastID},
				Block:   time.Second,
				Count:   1,
			}).Result()
			if err != nil && err != redis.Nil {
				break
			}

			for _, result := range results {
				for _, message := range result.Messages {
					data, ok := message.Values["result"].(string)
					if !ok {
						continue
					}
					c.Write([]byte(fmt.Sprintf("data: %s\n\n", data)))
					lastID = message.ID
				}
			}
			// Flushing is not supported in fasthttp, so we skip this step.
		}
		return nil
	}
}

// Handler untuk POST /api/search (publish request dan streaming hasil)
func FlightSearchHandler(c *fiber.Ctx) error {
	var request models.FlightSearchRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	redisClient := utils.NewRedisClient("redis:6379", "", 0)
	err := redisClient.Publish("flight-search", request)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to publish request"})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "Search initiated"})
}
