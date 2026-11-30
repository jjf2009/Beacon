package incident

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts a new incident with 'open' status and started_at set to now.
func (r *Repository) Create(endpointID string) (Incident, error) {
	query := `
		INSERT INTO incidents (id, endpoint_id, status, started_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text, endpoint_id::text, status, started_at, resolved_at`

	id := uuid.New().String()
	var i Incident
	err := r.db.QueryRow(query, id, endpointID, "open", time.Now(), nil).Scan(
		&i.ID,
		&i.EndpointID,
		&i.Status,
		&i.StartedAt,
		&i.ResolvedAt,
	)
	if err != nil {
		return Incident{}, err
	}

	return i, nil
}

// CountRecentFailures counts how many of the 3 most recent checks for an endpoint have status 'down'.
func (r *Repository) CountRecentFailures(endpointID string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM (
			SELECT status
			FROM checks
			WHERE endpoint_id = $1
			ORDER BY checked_at DESC
			LIMIT 3
		) sub
		WHERE status = 'down'`

	var count int
	err := r.db.QueryRow(query, endpointID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetOpenIncident returns the currently active (open or investigating) incident for an endpoint.
// Returns nil, nil if no open incident exists.
func (r *Repository) GetOpenIncident(endpointID string) (*Incident, error) {
	query := `
		SELECT id::text, endpoint_id::text, status, started_at, resolved_at
		FROM incidents
		WHERE endpoint_id = $1 AND status != 'resolved'
		ORDER BY started_at DESC LIMIT 1`

	var i Incident
	err := r.db.QueryRow(query, endpointID).Scan(
		&i.ID,
		&i.EndpointID,
		&i.Status,
		&i.StartedAt,
		&i.ResolvedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &i, nil
}

// Resolve marks an active incident as 'resolved' and sets resolved_at to now.
func (r *Repository) Resolve(incidentID string) (Incident, error) {
	query := `
		UPDATE incidents
		SET status = 'resolved', resolved_at = $1
		WHERE id = $2
		RETURNING id::text, endpoint_id::text, status, started_at, resolved_at`

	var i Incident
	err := r.db.QueryRow(query, time.Now(), incidentID).Scan(
		&i.ID,
		&i.EndpointID,
		&i.Status,
		&i.StartedAt,
		&i.ResolvedAt,
	)
	if err == sql.ErrNoRows {
		return Incident{}, fmt.Errorf("incident %s not found", incidentID)
	}
	if err != nil {
		return Incident{}, err
	}

	return i, nil
}

// ListOpen returns all ongoing incidents (status != 'resolved'), sorted by started_at DESC.
func (r *Repository) ListOpen() ([]Incident, error) {
	query := `
		SELECT id::text, endpoint_id::text, status, started_at, resolved_at
		FROM incidents
		WHERE status != 'resolved'
		ORDER BY started_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	incidents := []Incident{}
	for rows.Next() {
		var i Incident
		if err := rows.Scan(&i.ID, &i.EndpointID, &i.Status, &i.StartedAt, &i.ResolvedAt); err != nil {
			return nil, err
		}
		incidents = append(incidents, i)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return incidents, nil
}

// GetById retrieves a specific incident by its ID.
func (r *Repository) GetById(id string) (Incident, error) {
	query := `
		SELECT id::text, endpoint_id::text, status, started_at, resolved_at
		FROM incidents
		WHERE id = $1`

	var i Incident
	err := r.db.QueryRow(query, id).Scan(
		&i.ID,
		&i.EndpointID,
		&i.Status,
		&i.StartedAt,
		&i.ResolvedAt,
	)
	if err == sql.ErrNoRows {
		return Incident{}, fmt.Errorf("incident %s not found", id)
	}
	if err != nil {
		return Incident{}, err
	}

	return i, nil
}

// UpdateStatus updates the status of an incident (e.g. 'investigating' or 'resolved').
// DID NOT UNDERSTAND TTHE SQL QUIRES HERE 
func (r *Repository) UpdateStatus(id string, status string) (Incident, error) {
	query := `
		UPDATE incidents
		SET status = $1,
		    resolved_at = CASE WHEN $1 = 'resolved' THEN COALESCE(resolved_at, NOW()) ELSE resolved_at END
		WHERE id = $2
		RETURNING id::text, endpoint_id::text, status, started_at, resolved_at`

	var i Incident
	err := r.db.QueryRow(query, status, id).Scan(
		&i.ID,
		&i.EndpointID,
		&i.Status,
		&i.StartedAt,
		&i.ResolvedAt,
	)
	if err == sql.ErrNoRows {
		return Incident{}, fmt.Errorf("incident %s not found", id)
	}
	if err != nil {
		return Incident{}, err
	}

	return i, nil
}

// ListByEndpoint returns all incidents for a specific endpoint, sorted by newest first.
func (r *Repository) ListByEndpoint(endpointID string) ([]Incident, error) {
	query := `
		SELECT id::text, endpoint_id::text, status, started_at, resolved_at
		FROM incidents
		WHERE endpoint_id = $1
		ORDER BY started_at DESC`

	rows, err := r.db.Query(query, endpointID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	incidents := []Incident{}
	for rows.Next() {
		var i Incident
		if err := rows.Scan(&i.ID, &i.EndpointID, &i.Status, &i.StartedAt, &i.ResolvedAt); err != nil {
			return nil, err
		}
		incidents = append(incidents, i)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return incidents, nil
}
