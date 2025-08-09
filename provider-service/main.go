package main

import (
    "context"
    "log"
    "time"

    "github.com/go-redis/redis/v8"
)

var ctx = context.Background()

func main() {
    rdb := redis.NewClient(&redis.Options{
        Addr: "redis:6379",
    })

    for {
        // Consume messages from the Redis stream
        messages, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
            Group:    "flight_provider_group",
            Consumer: "provider_service",
            Streams:  []string{"flight_requests", "$"},
            Count:    1,
            Block:    0,
        }).Result()

        if err != nil {
            log.Println("Error reading from stream:", err)
            time.Sleep(1 * time.Second)
            continue
        }

        for _, message := range messages {
            for _, msg := range message.Messages {
                // Simulate fetching flight data
                flightData := simulateFlightAPI(msg.Values["request"].(string))

                // Publish results back to the stream
                _, err := rdb.XAdd(ctx, &redis.XAddArgs{
                    Stream: "flight_results",
                    Values: map[string]interface{}{"result": flightData},
                }).Result()

                if err != nil {
                    log.Println("Error publishing results:", err)
                }

                // Acknowledge the message
                _, err = rdb.XAck(ctx, "flight_requests", "flight_provider_group", msg.ID).Result()
                if err != nil {
                    log.Println("Error acknowledging message:", err)
                }
            }
        }
    }
}

func simulateFlightAPI(request string) string {
    // Simulate a delay for the API call
    time.Sleep(2 * time.Second)
    return "Flight data for request: " + request
}