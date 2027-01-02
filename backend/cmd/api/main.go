package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jjf2009/beacon/backend/internal/alerting"
	"github.com/jjf2009/beacon/backend/internal/check"
	"github.com/jjf2009/beacon/backend/internal/config"
	"github.com/jjf2009/beacon/backend/internal/database"
	"github.com/jjf2009/beacon/backend/internal/endpoint"
	"github.com/jjf2009/beacon/backend/internal/incident"
	"github.com/jjf2009/beacon/backend/internal/server"
	"github.com/jjf2009/beacon/backend/internal/telemetry"
	"github.com/jjf2009/beacon/backend/internal/worker"
	redis "github.com/redis/go-redis/v9"
)




func main() {
	cfg := config.MustLoad()

	tp, err := telemetry.InitTracer("beacon-api")
	if err != nil {
		slog.Error("failed to initialize tracer", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			slog.Error("failed to shutdown tracer", "error", err)
		}
	}()

	db, err := database.New(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	endpointRepo := endpoint.NewRepository(db)
	checkRepo := check.NewRepository(db)
	alerter := alerting.NewDiscordAlerter(cfg.DiscordWebHook)
	irepo := incident.NewRepository(db)
	isvc := incident.NewService(irepo, endpointRepo, nil, nil, alerter)


	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	w := worker.New(endpointRepo, checkRepo,isvc)
	go w.Start(ctx)

	var rdb *redis.Client
	if cfg.Redis.Addr != "" {
		rdb = redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})
		defer rdb.Close()
	}

	srv := server.New(cfg.HTTPServer.Addr, db, alerter, rdb)
	slog.Info("server started", "addr", cfg.HTTPServer.Addr)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server: ", err)
		}
	}()


	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("failed to shutdown server", "error", err)
	}

	slog.Info("server shutdown successfully")
}
