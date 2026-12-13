package incident

import (
	"time"

	"github.com/jjf2009/beacon/backend/internal/deployment"
)

type Incident struct {
	ID         string     `json:"id"`
	EndpointID string     `json:"endpoint_id"`
	Status     string     `json:"status"`
	StartedAt  time.Time  `json:"started_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

type IncidentDetail struct {
	Incident
	RecentDeploy    *deployment.Deployment `json:"recent_deploy,omitempty"`
	TimeSinceDeploy string                 `json:"time_since_deploy,omitempty"`
}
