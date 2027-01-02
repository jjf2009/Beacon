package alertchannel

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

func (r *Repository) Create(projectID, channelType, webhookURL string) (AlertChannel, error) {
	query := `
		INSERT INTO alert_channels (id, project_id, type, webhook_url, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text, project_id::text, type, webhook_url, created_at`

	id := uuid.New().String()
	var c AlertChannel
	err := r.db.QueryRow(query, id, projectID, channelType, webhookURL, time.Now()).Scan(
		&c.ID,
		&c.ProjectID,
		&c.Type,
		&c.WebhookURL,
		&c.CreatedAt,
	)
	if err != nil {
		return AlertChannel{}, err
	}
	return c, nil
}

func (r *Repository) ListByProject(projectID string) ([]AlertChannel, error) {
	query := `
		SELECT id::text, project_id::text, type, webhook_url, created_at
		FROM alert_channels
		WHERE project_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	channels := []AlertChannel{}
	for rows.Next() {
		var c AlertChannel
		if err := rows.Scan(&c.ID, &c.ProjectID, &c.Type, &c.WebhookURL, &c.CreatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, c)
	}
	return channels, rows.Err()
}

func (r *Repository) Delete(id string) (AlertChannel, error) {
	query := `
		DELETE FROM alert_channels
		WHERE id = $1
		RETURNING id::text, project_id::text, type, webhook_url, created_at`

	var c AlertChannel
	err := r.db.QueryRow(query, id).Scan(
		&c.ID,
		&c.ProjectID,
		&c.Type,
		&c.WebhookURL,
		&c.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return AlertChannel{}, fmt.Errorf("alert channel %s not found", id)
	}
	if err != nil {
		return AlertChannel{}, err
	}
	return c, nil
}
