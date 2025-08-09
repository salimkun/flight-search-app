package utils

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(addr string, password string, db int) *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisClient{client: rdb}
}

func (r *RedisClient) Publish(stream string, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	_, err = r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		Values: map[string]interface{}{"data": data},
	}).Result()
	return err
}

func (r *RedisClient) Subscribe(stream string) ([]redis.XStream, error) {
	result, err := r.client.XRead(ctx, &redis.XReadArgs{
		Streams: []string{stream, "0"},
		Block:   0,
		Count:   1,
	}).Result()
	return result, err
}

// SubscribeToStream subscribes to the "flight-search" Redis channel.
func (r *RedisClient) SubscribeToStream() *redis.PubSub {
	return r.client.Subscribe(context.Background(), "flight-search")
}

func (r *RedisClient) Acknowledge(stream string, messageID string) error {
	_, err := r.client.XAck(ctx, stream, "flight-search-group", messageID).Result()
	return err
}
