package deployment

import "time"

type Deployment struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	Version     string    `json:"version"`
	Commit      string    `json:"commit"`
	Environment string    `json:"environment"`
	DeployedAt  time.Time `json:"deployed_at"`
	DeployedBy  string    `json:"deployed_by"`
}
