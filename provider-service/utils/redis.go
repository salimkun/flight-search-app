package utils

import (
	"context"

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
	_, err := r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		Values: message,
	}).Result()
	return err
}

func (r *RedisClient) Subscribe(stream string) ([]redis.XStream, error) {
	result, err := r.client.XRead(ctx, &redis.XReadArgs{
		Streams: []string{stream, "$"},
		Block:   0,
		Count:   1,
	}).Result()
	return result, err
}

func (r *RedisClient) Acknowledge(stream string, messageID string) error {
	_, err := r.client.XAck(ctx, stream, "flight-provider-group", messageID).Result()
	return err
}
