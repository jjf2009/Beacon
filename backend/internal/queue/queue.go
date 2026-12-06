package queue

import (
	"context"
	"time"
)

type CheckJob struct {
    EndpointId  string `json:"endpoint_id"`
	URL          string `json:"url"`
    Attempt         int `json:"attempt"`
	EnqueuedAt  time.Time `json:"enqueued_at"`
}



type Queue interface {
    Enqueue(ctx context.Context , job CheckJob) error
	Dequeue(ctx context.Context,timeout time.Duration) (*CheckJob,error)
}