package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/jjf2009/beacon/backend/internal/alerting"
	"github.com/jjf2009/beacon/backend/internal/check"
	"github.com/jjf2009/beacon/backend/internal/deployment"
	"github.com/jjf2009/beacon/backend/internal/endpoint"
	"github.com/jjf2009/beacon/backend/internal/incident"
	"github.com/jjf2009/beacon/backend/internal/project"
	"github.com/jjf2009/beacon/backend/internal/stats"
	"github.com/jjf2009/beacon/backend/internal/status"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	redis "github.com/redis/go-redis/v9"
)

func New(addr string, db *sql.DB, alerter alerting.Alerter, rdb *redis.Client) *http.Server {
	router := http.NewServeMux()

	

	// project routes
	prepo := project.NewRepository(db)
	psvc := project.NewService(prepo)
	router.HandleFunc("GET /api/projects", project.List(psvc))
	router.HandleFunc("POST /api/projects", project.Create(psvc))

	// endpoint routes
	erepo := endpoint.NewRepository(db)
	esvc := endpoint.NewService(erepo)
	router.HandleFunc("POST /api/endpoints", endpoint.Create(esvc))
	router.HandleFunc("GET /api/endpoints", endpoint.List(esvc))
	router.HandleFunc("GET /api/endpoints/{id}", endpoint.GetById(esvc))
	router.HandleFunc("DELETE /api/endpoints/{id}", endpoint.Delete(esvc))

	// deployment routes
	drepo := deployment.NewRepository(db)
	dsvc := deployment.NewService(drepo)
	router.HandleFunc("POST /api/projects/{id}/deployments", deployment.Create(dsvc))
	router.HandleFunc("GET /api/projects/{id}/deployments", deployment.ListByProject(dsvc))

	// check routes — run a manual check + view history
	crepo := check.NewRepository(db)
	csvc := check.NewService(crepo, erepo)
	irepo := incident.NewRepository(db)
	isvc := incident.NewService(irepo, erepo, drepo, alerter)

	// public status route (no auth)
	stsvc := status.NewService(erepo, irepo, rdb)
	router.HandleFunc("GET /api/public/status", status.GetPublicStatus(stsvc))
	router.HandleFunc("POST /api/endpoints/{id}/check", check.RunCheck(esvc, crepo,isvc))
	router.HandleFunc("GET /api/endpoints/{id}/checks", check.ListChecks(csvc))

	// stats routes
	srepo := stats.NewRepository(db)
	ssvc := stats.NewService(srepo, erepo)
	router.HandleFunc("GET /api/endpoints/{id}/stats", stats.GetStats(ssvc))

	//incident routes 

	router.HandleFunc("GET /api/incidents",incident.ListOpen(isvc))
	router.HandleFunc("GET /api/incidents/{id}",incident.GetById(isvc))
	router.HandleFunc("PUT /api/incidents/{id}/status",incident.UpdateStatus(isvc))
	router.HandleFunc("GET /api/endpoints/{id}/incidents",incident.ListByEndpoint(isvc))

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	router.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := db.PingContext(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"error","database":"down"}`))
			return
		}
		if rdb != nil {
			if err := rdb.Ping(r.Context()).Err(); err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				w.Write([]byte(`{"status":"error","redis":"down"}`))
				return
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	router.Handle("GET /metrics", promhttp.Handler())

	return &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}
