package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	Client    *redis.Client
	QueueName string
}

func NewRedisQueue(client *redis.Client, queueName string) *RedisQueue {
	return &RedisQueue{Client: client, QueueName: queueName}
}

func (q *RedisQueue) Enqueue(ctx context.Context, job CheckJob) error {
	if job == (CheckJob{}) {
		return nil
	}

	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}

	if err := q.Client.LPush(ctx, q.QueueName, data).Err(); err != nil {
		return fmt.Errorf("failed to push job: %w", err)
	}

	return nil
}

func (q *RedisQueue) Dequeue(ctx context.Context, timeout time.Duration) (*CheckJob, error) {
	// BRPop blocks until an item is available or timeout expires.
	// It returns a 2-element slice: [queueName, value].
	result, err := q.Client.BRPop(ctx, timeout, q.QueueName).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil // timeout reached, no job available
		}
		return nil, fmt.Errorf("failed to pop job: %w", err)
	}

	var job CheckJob
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job: %w", err)
	}

	return &job, nil
}
