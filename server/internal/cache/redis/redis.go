package redis

import (
	"context"
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Client struct {
	RDB *redis.Client
}

func New(addr, password string, db int) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	return &Client{RDB: rdb}
}

func (c *Client) PublishSummaryProgress(ctx context.Context, summaryID uuid.UUID, event interface{}) error {
	ch := summaryID.String()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return c.RDB.Publish(ctx, ch, data).Err()
}

// Returns a PubSub instance for a summaryID
func (c *Client) SubscribeSummaryProgress(ctx context.Context, summaryID uuid.UUID) *redis.PubSub {
	return c.RDB.Subscribe(ctx, summaryID.String())
}
