package incident

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository{
	return &Repository{db:db}
}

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


