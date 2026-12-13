package status

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jjf2009/beacon/backend/internal/endpoint"
	"github.com/jjf2009/beacon/backend/internal/incident"
	redis "github.com/redis/go-redis/v9"
)

const (
	publicStatusCacheKey = "public:status"
	publicStatusCacheTTL = 30 * time.Second
)

type Service struct {
	endpointRepo *endpoint.Repository
	incidentRepo *incident.Repository
	rdb          *redis.Client
}

func NewService(endpointRepo *endpoint.Repository, incidentRepo *incident.Repository, rdb *redis.Client) *Service {
	return &Service{
		endpointRepo: endpointRepo,
		incidentRepo: incidentRepo,
		rdb:          rdb,
	}
}

func (s *Service) GetPublicStatus(ctx context.Context) (StatusResponse, error) {
	// 1. Try Redis cache first
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, publicStatusCacheKey).Result(); err == nil {
			var resp StatusResponse
			if err := json.Unmarshal([]byte(cached), &resp); err == nil {
				return resp, nil
			}
		}
	}

	// 2. Cache miss — compute from DB
	endpoints, err := s.endpointRepo.List()
	if err != nil {
		return StatusResponse{}, err
	}

	openIncidents, err := s.incidentRepo.ListOpen()
	if err != nil {
		return StatusResponse{}, err
	}

	// Map endpointID -> active incident status and endpointID -> name
	incByEndpoint := make(map[string]string, len(openIncidents))
	for _, inc := range openIncidents {
		// 'open' (outage) takes precedence over 'investigating' (degraded)
		if existing, ok := incByEndpoint[inc.EndpointID]; !ok || existing != "open" {
			incByEndpoint[inc.EndpointID] = inc.Status
		}
	}

	endpointNames := make(map[string]string, len(endpoints))
	components := make([]ComponentStatus, 0, len(endpoints))
	overallStatus := "operational"

	if len(endpoints) == 0 {
		overallStatus = "unknown"
	}

	for _, ep := range endpoints {
		endpointNames[ep.ID] = ep.Name
		compStatus := "operational"

		if incStatus, hasIncident := incByEndpoint[ep.ID]; hasIncident {
			if incStatus == "open" {
				compStatus = "outage"
				overallStatus = "outage"
			} else if incStatus == "investigating" {
				compStatus = "degraded"
				if overallStatus != "outage" {
					overallStatus = "degraded"
				}
			}
		}

		components = append(components, ComponentStatus{
			Name:   ep.Name,
			Status: compStatus,
		})
	}

	publicIncidents := make([]PublicIncident, 0, len(openIncidents))
	for _, inc := range openIncidents {
		name := endpointNames[inc.EndpointID]
		if name == "" {
			name = "Unknown Service"
		}
		publicIncidents = append(publicIncidents, PublicIncident{
			EndpointName: name,
			Status:       inc.Status,
			StartedAt:    inc.StartedAt,
		})
	}

	resp := StatusResponse{
		Status:     overallStatus,
		Components: components,
		Incidents:  publicIncidents,
		UpdatedAt:  time.Now(),
	}

	// 3. Store in Redis cache
	if s.rdb != nil {
		if data, err := json.Marshal(resp); err == nil {
			if err := s.rdb.Set(ctx, publicStatusCacheKey, data, publicStatusCacheTTL).Err(); err != nil {
				slog.Warn("failed to cache public status", "error", err)
			}
		}
	}

	return resp, nil
}
