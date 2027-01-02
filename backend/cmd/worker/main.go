package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jjf2009/beacon/backend/internal/alerting"
	"github.com/jjf2009/beacon/backend/internal/check"
	"github.com/jjf2009/beacon/backend/internal/checker"
	"github.com/jjf2009/beacon/backend/internal/config"
	"github.com/jjf2009/beacon/backend/internal/database"
	"github.com/jjf2009/beacon/backend/internal/endpoint"
	"github.com/jjf2009/beacon/backend/internal/incident"
	"github.com/jjf2009/beacon/backend/internal/metrics"
	"github.com/jjf2009/beacon/backend/internal/queue"
	redis "github.com/redis/go-redis/v9"
)

const maxAttempts = 3

func main() {
	cfg := config.MustLoad()

	db, err := database.New(cfg)
	if err != nil {
		slog.Error("worker: failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Addr,
	})
	defer rdb.Close()

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("worker: failed to connect to redis", "addr", cfg.Redis.Addr, "error", err)
		os.Exit(1)
	}

	endpointRepo := endpoint.NewRepository(db)
	checkRepo := check.NewRepository(db)
	incidentRepo := incident.NewRepository(db)
	alerter := alerting.NewDiscordAlerter(cfg.DiscordWebHook)
	incidentSvc := incident.NewService(incidentRepo, endpointRepo, nil, nil, alerter)

	q := queue.NewRedisQueue(rdb, "check_jobs")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	slog.Info("queue worker started", "redis", cfg.Redis.Addr, "queue", "check_jobs")

	for {
		if ctx.Err() != nil {
			slog.Info("queue worker stopping")
			return
		}

		job, err := q.Dequeue(ctx, 5*time.Second)
		if err != nil {
			if ctx.Err() != nil {
				slog.Info("queue worker stopping")
				return
			}
			slog.Error("worker: failed to dequeue job", "error", err)
			time.Sleep(time.Second)
			continue
		}

		if job == nil {
			continue // timeout, no job available
		}

		result := checker.Check(job.URL)
		metrics.TotalJobs.Inc()

		if _, err := checkRepo.Save(job.EndpointId, result); err != nil {
			metrics.JobsFailed.Inc()
			slog.Error("worker: failed to save check", "endpoint_id", job.EndpointId, "error", err)
		}

		if err := incidentSvc.EvaluateAfterCheck(job.EndpointId, result); err != nil {
			slog.Error("worker: failed to evaluate incident", "endpoint_id", job.EndpointId, "error", err)
		}

		slog.Info("worker: check done",
			"endpoint_id", job.EndpointId,
			"url", job.URL,
			"status", result.Status,
			"latency_ms", result.ResponseTime,
			"attempt", job.Attempt,
		)

		// Retry failed checks up to maxAttempts
		if result.Status == "down" {
			if job.Attempt < maxAttempts {
				job.Attempt++
				job.EnqueuedAt = time.Now()
				if err := q.Enqueue(ctx, *job); err != nil {
					slog.Error("worker: failed to re-enqueue job", "endpoint_id", job.EndpointId, "attempt", job.Attempt, "error", err)
				}
			} else {
				metrics.JobsFailed.Inc()
			}
		}
	}
}
