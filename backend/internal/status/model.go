package status

import "time"

type StatusResponse struct {
	Status     string            `json:"status"` // operational, degraded, outage, unknown
	Components []ComponentStatus `json:"components"`
	Incidents  []PublicIncident  `json:"incidents"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

type ComponentStatus struct {
	Name   string `json:"name"`
	Status string `json:"status"` // operational, degraded, outage
}

type PublicIncident struct {
	EndpointName string    `json:"endpoint_name"`
	Status       string    `json:"status"`
	StartedAt    time.Time `json:"started_at"`
}
