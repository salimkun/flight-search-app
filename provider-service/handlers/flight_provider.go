package handlers

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"flight-search-app/provider-service/utils" // pastikan import path sesuai struktur project

	"github.com/go-redis/redis/v8"
)

// Struct hasil yang akan dikirim ke stream hasil
type FlightResult struct {
	ID            string  `json:"id"`
	Airline       string  `json:"airline"`
	FlightNumber  string  `json:"flight_number"`
	From          string  `json:"from"`
	To            string  `json:"to"`
	DepartureTime string  `json:"departure_time"`
	ArrivalTime   string  `json:"arrival_time"`
	Price         float64 `json:"price"`
	Currency      string  `json:"currency"`
	Available     bool    `json:"available"`
}

var ctx = context.Background()

func ProcessFlightSearch(redisClient *redis.Client) {
	// Load mock data dari utils
	flights, err := utils.LoadMockFlights("provider-service/utils/sample.json")
	if err != nil {
		log.Fatalf("Failed to load mock flights: %v", err)
	}

	for {
		streamName := "flight_search_requests"
		messages, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "flight_provider_group",
			Consumer: "provider_service",
			Streams:  []string{streamName, "$"},
			Block:    0,
			Count:    1,
		}).Result()

		if err != nil {
			log.Println("Error reading from stream:", err)
			time.Sleep(1 * time.Second)
			continue
		}

		for _, message := range messages {
			for _, msg := range message.Messages {
				// Ambil flight_id dari message
				flightID, ok := msg.Values["flight_id"].(string)
				if !ok {
					log.Println("flight_id not found in message")
					continue
				}

				// Cari data mock yang sesuai flightID
				var selected utils.FlightMock
				for _, f := range flights {
					if f.ID == flightID {
						selected = f
						break
					}
				}
				// Jika tidak ditemukan, ambil random
				if selected.ID == "" && len(flights) > 0 {
					selected = flights[rand.Intn(len(flights))]
				}

				// Buat FlightResult dari mock
				result := FlightResult{
					ID:            selected.ID,
					Airline:       selected.Airline,
					FlightNumber:  selected.FlightNumber,
					From:          selected.From,
					To:            selected.To,
					DepartureTime: selected.DepartureTime,
					ArrivalTime:   selected.ArrivalTime,
					Price:         selected.Price,
					Currency:      selected.Currency,
					Available:     selected.Available,
				}

				// Publish the result back to the Redis stream
				resultJSON, _ := json.Marshal(result)
				_, err := redisClient.XAdd(ctx, &redis.XAddArgs{
					Stream: "flight_search_results",
					Values: map[string]interface{}{"result": resultJSON},
				}).Result()

				if err != nil {
					log.Println("Error publishing result:", err)
				}

				// Acknowledge the message
				_, err = redisClient.XAck(ctx, streamName, "flight_provider_group", msg.ID).Result()
				if err != nil {
					log.Println("Error acknowledging message:", err)
				}
			}
		}
	}
}
