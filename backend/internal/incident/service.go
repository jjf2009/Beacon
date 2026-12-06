package incident

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/jjf2009/beacon/backend/internal/alerting"
	"github.com/jjf2009/beacon/backend/internal/checker"
	"github.com/jjf2009/beacon/backend/internal/endpoint"
)

type Service struct {
	repo         *Repository
	endpointRepo *endpoint.Repository
	alerter      alerting.Alerter
}

func NewService(repo *Repository, endpointRepo *endpoint.Repository, alerter alerting.Alerter) *Service {
	return &Service{
		repo:         repo,
		endpointRepo: endpointRepo,
		alerter:      alerter,
	}
}

// EvaluateAfterCheck is called after every check result is recorded.
// Detection rules:
// - 3 consecutive DOWN checks -> create OPEN incident (with deduplication).
// - 1 UP check (while an incident is open) -> auto-resolve to RESOLVED.
func (s *Service) EvaluateAfterCheck(endpointID string, result checker.CheckResult) error {
	switch result.Status {
	case "down":
		// Count how many of the 3 most recent checks failed
		failCount, err := s.repo.CountRecentFailures(endpointID)
		if err != nil {
			return fmt.Errorf("failed to count recent failures: %w", err)
		}

		// Trigger incident creation only on 3 consecutive failures
		if failCount >= 3 {
			// Deduplication: verify no active incident already exists for this endpoint
			activeIncident, err := s.repo.GetOpenIncident(endpointID)
			if err != nil {
				return fmt.Errorf("failed to query active incident: %w", err)
			}

			// Only open a new incident if there is none active
			if activeIncident == nil {
				created, err := s.repo.Create(endpointID)
				if err != nil {
					return fmt.Errorf("failed to create incident: %w", err)
				}
				slog.Warn("incident opened", "endpoint_id", endpointID, "incident_id", created.ID)

				if s.alerter != nil {
					ep, err := s.endpointRepo.GetById(endpointID)
					if err != nil {
						slog.Error("failed to fetch endpoint for alert", "endpoint_id", endpointID, "error", err)
					} else {
						go func() {
							if err := s.alerter.SendIncidentAlert(created.ID, created.StartedAt, ep); err != nil {
								slog.Error("failed to send incident alert", "incident_id", created.ID, "error", err)
							}
						}()
					}
				}
			}
		}

	case "up":
		// If endpoint is back up, check for any open incident and resolve it
		activeIncident, err := s.repo.GetOpenIncident(endpointID)
		if err != nil {
			return fmt.Errorf("failed to query active incident: %w", err)
		}

		if activeIncident != nil {
			resolved, err := s.repo.Resolve(activeIncident.ID)
			if err != nil {
				return fmt.Errorf("failed to resolve incident: %w", err)
			}
			slog.Info("incident auto-resolved", "endpoint_id", endpointID, "incident_id", resolved.ID)

			if s.alerter != nil {
				ep, err := s.endpointRepo.GetById(endpointID)
				if err != nil {
					slog.Error("failed to fetch endpoint for resolved alert", "endpoint_id", endpointID, "error", err)
				} else {
					resolvedAt := time.Now()
					if resolved.ResolvedAt != nil {
						resolvedAt = *resolved.ResolvedAt
					}
					go func() {
						if err := s.alerter.SendResolvedAlert(resolved.ID, resolvedAt, ep); err != nil {
							slog.Error("failed to send resolved alert", "incident_id", resolved.ID, "error", err)
						}
					}()
				}
			}
		}
	}

	return nil
}

// ListOpen returns all ongoing incidents (status != 'resolved').
func (s *Service) ListOpen() ([]Incident, error) {
	return s.repo.ListOpen()
}

// GetById returns a single incident by ID.
func (s *Service) GetById(id string) (Incident, error) {
	return s.repo.GetById(id)
}

// UpdateStatus updates the status of an incident ('open', 'investigating', 'resolved').
func (s *Service) UpdateStatus(id string, status string) (Incident, error) {
	switch status {
	case "open", "investigating", "resolved":
		// valid status
	default:
		return Incident{}, fmt.Errorf("invalid status %q (must be 'open', 'investigating', or 'resolved')", status)
	}

	return s.repo.UpdateStatus(id, status)
}

// ListByEndpoint returns all incidents for an endpoint after verifying the endpoint exists.
func (s *Service) ListByEndpoint(endpointID string) ([]Incident, error) {
	if s.endpointRepo != nil {
		if _, err := s.endpointRepo.GetById(endpointID); err != nil {
			return nil, err
		}
	}

	return s.repo.ListByEndpoint(endpointID)
}
