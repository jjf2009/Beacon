package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jjf2009/beacon/backend/internal/endpoint"
	"github.com/jjf2009/beacon/backend/internal/queue"
)

type Scheduler struct {
	mu       sync.Mutex
	jobs     map[string]*Job
	queuesvc queue.Queue
}

func New(q queue.Queue) *Scheduler {
	return &Scheduler{jobs: make(map[string]*Job), queuesvc: q}
}

func (s *Scheduler) AddJob(ep endpoint.Endpoint) {
	s.mu.Lock()
	if _, exists := s.jobs[ep.ID]; exists {
		s.mu.Unlock()
		return
	}

	ticker := time.NewTicker(time.Duration(ep.Interval) * time.Second)
	stop := make(chan struct{})
	s.jobs[ep.ID] = &Job{endpoint: ep, ticker: ticker, stop: stop}
	s.mu.Unlock()

	go func() {
		for {
			select {
			case <-ticker.C:
				job := queue.CheckJob{
					EndpointId: ep.ID,
					URL:        ep.URL,
					Attempt:    1,
					EnqueuedAt: time.Now(),
				}
				if err := s.queuesvc.Enqueue(context.Background(), job); err != nil {
					slog.Error("scheduler: failed to enqueue job", "endpoint", ep.Name, "error", err)
					continue
				}
			case <-stop:
				ticker.Stop()
				return
			}
		}
	}()
}

func (s *Scheduler) RemoveJob(id string) {
	s.mu.Lock()
	value, ok := s.jobs[id]
	if ok {
		close(value.stop)
		delete(s.jobs, id)
	} else {
		slog.Error("Scheduler does not exist", "id", id)
	}
	s.mu.Unlock()
}
