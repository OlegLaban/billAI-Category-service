package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	logger "github.com/clhupep/simple-logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	UserCreatedChannel = "user-created"
	CategoryQueue      = "billai:category"
	ResultPrefix       = "billai:result:"
	resultTTL          = 10 * time.Minute
)

type UserCreatedEvent struct {
	UserID uuid.UUID `json:"user_id"`
}

type RedisBroker struct {
	client *redis.Client
	logger *logger.Logger
}

func NewRedisBroker(addr string, l *logger.Logger) (*RedisBroker, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}
	return &RedisBroker{client: client, logger: l}, nil
}

func (b *RedisBroker) SubscribeUserCreated(ctx context.Context, handler func(context.Context, uuid.UUID) error) error {
	sub := b.client.Subscribe(ctx, UserCreatedChannel)
	defer sub.Close()
	if _, err := sub.Receive(ctx); err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}
	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			var event UserCreatedEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				b.logger.Error("failed to unmarshal event", err)
				continue
			}
			if err := handler(ctx, event.UserID); err != nil {
				b.logger.Error("failed to handle user created event: %v", err)
			}
			b.logger.Info("Recived message from user created event: ", event.UserID)
		}
	}
}

func (b *RedisBroker) Dequeue(ctx context.Context) ([]byte, error) {
	res, err := b.client.BLPop(ctx, 0, CategoryQueue).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to read category queue: %w", err)
	}
	return []byte(res[1]), nil
}

func (b *RedisBroker) SaveResult(ctx context.Context, id string, payload []byte) error {
	if err := b.client.Set(ctx, ResultPrefix+id, payload, resultTTL).Err(); err != nil {
		return fmt.Errorf("failed to save result: %w", err)
	}
	return nil
}

func (b *RedisBroker) Close() error {
	return b.client.Close()
}
