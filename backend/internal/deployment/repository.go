package deployment

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts a new deployment record for a project.
func (r *Repository) Create(projectID, version, commit, environment, deployedBy string) (Deployment, error) {
	if environment == "" {
		environment = "production"
	}

	query := `
		INSERT INTO deployments (id, project_id, version, commit, environment, deployed_at, deployed_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, project_id::text, version, commit, environment, deployed_at, deployed_by`

	id := uuid.New().String()
	var d Deployment
	err := r.db.QueryRow(query, id, projectID, version, commit, environment, time.Now(), deployedBy).Scan(
		&d.ID,
		&d.ProjectID,
		&d.Version,
		&d.Commit,
		&d.Environment,
		&d.DeployedAt,
		&d.DeployedBy,
	)
	if err != nil {
		return Deployment{}, err
	}

	return d, nil
}

// ListByProject returns all deployments for a project, newest first.
func (r *Repository) ListByProject(projectID string) ([]Deployment, error) {
	query := `
		SELECT id::text, project_id::text, version, commit, environment, deployed_at, deployed_by
		FROM deployments
		WHERE project_id = $1
		ORDER BY deployed_at DESC`

	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	deployments := []Deployment{}
	for rows.Next() {
		var d Deployment
		if err := rows.Scan(
			&d.ID,
			&d.ProjectID,
			&d.Version,
			&d.Commit,
			&d.Environment,
			&d.DeployedAt,
			&d.DeployedBy,
		); err != nil {
			return nil, err
		}
		deployments = append(deployments, d)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return deployments, nil
}

// GetLatestBefore returns the most recent deployment for a project that occurred before the given timestamp.
// Returns (nil, nil) if no deployment exists before that time.
func (r *Repository) GetLatestBefore(projectID string, before time.Time) (*Deployment, error) {
	query := `
		SELECT id::text, project_id::text, version, commit, environment, deployed_at, deployed_by
		FROM deployments
		WHERE project_id = $1
		  AND deployed_at < $2
		ORDER BY deployed_at DESC
		LIMIT 1`

	var d Deployment
	err := r.db.QueryRow(query, projectID, before).Scan(
		&d.ID,
		&d.ProjectID,
		&d.Version,
		&d.Commit,
		&d.Environment,
		&d.DeployedAt,
		&d.DeployedBy,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &d, nil
}
