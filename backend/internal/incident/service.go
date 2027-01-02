package incident

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/jjf2009/beacon/backend/internal/alertchannel"
	"github.com/jjf2009/beacon/backend/internal/alerting"
	"github.com/jjf2009/beacon/backend/internal/checker"
	"github.com/jjf2009/beacon/backend/internal/deployment"
	"github.com/jjf2009/beacon/backend/internal/endpoint"
	"github.com/jjf2009/beacon/backend/internal/metrics"
)

type Service struct {
	repo             *Repository
	endpointRepo     *endpoint.Repository
	deployRepo       *deployment.Repository
	alertChannelRepo *alertchannel.Repository
	alerter          alerting.Alerter
}

func NewService(
	repo *Repository,
	endpointRepo *endpoint.Repository,
	deployRepo *deployment.Repository,
	alertChannelRepo *alertchannel.Repository,
	alerter alerting.Alerter,
) *Service {
	return &Service{
		repo:             repo,
		endpointRepo:     endpointRepo,
		deployRepo:       deployRepo,
		alertChannelRepo: alertChannelRepo,
		alerter:          alerter,
	}
}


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
				metrics.ActiveIncident.Inc()

				s.notifyIncidentOpened(endpointID, created)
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
			metrics.ActiveIncident.Dec()
			s.notifyIncidentResolved(endpointID, resolved)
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

// GetDetailById returns an incident correlated with the most recent deployment before it started.
func (s *Service) GetDetailById(id string) (IncidentDetail, error) {
	inc, err := s.repo.GetById(id)
	if err != nil {
		return IncidentDetail{}, err
	}

	detail := IncidentDetail{Incident: inc}

	if s.endpointRepo != nil && s.deployRepo != nil {
		ep, err := s.endpointRepo.GetById(inc.EndpointID)
		if err == nil {
			deploy, err := s.deployRepo.GetLatestBefore(ep.ProjectID, inc.StartedAt)
			if err == nil && deploy != nil {
				detail.RecentDeploy = deploy
				detail.TimeSinceDeploy = inc.StartedAt.Sub(deploy.DeployedAt).Round(time.Second).String()
			}
		}
	}

	return detail, nil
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

func (s *Service) alertersForProject(projectID string) []alerting.Alerter {
	var alerters []alerting.Alerter

	if s.alertChannelRepo != nil {
		channels, err := s.alertChannelRepo.ListByProject(projectID)
		if err != nil {
			slog.Error("failed to list alert channels for project", "project_id", projectID, "error", err)
		} else {
			for _, ch := range channels {
				switch ch.Type {
				case "discord":
					alerters = append(alerters, alerting.NewDiscordAlerter(ch.WebhookURL))
				case "slack":
					alerters = append(alerters, alerting.NewSlackAlerter(ch.WebhookURL))
				}
			}
		}
	}

	// Fall back to global alerter if no per-project channels are configured
	if len(alerters) == 0 && s.alerter != nil {
		alerters = append(alerters, s.alerter)
	}

	return alerters
}

func (s *Service) notifyIncidentOpened(endpointID string, created Incident) {
	ep, err := s.endpointRepo.GetById(endpointID)
	if err != nil {
		slog.Error("failed to fetch endpoint for alert", "endpoint_id", endpointID, "error", err)
		return
	}

	for _, a := range s.alertersForProject(ep.ProjectID) {
		a := a
		go func() {
			if err := a.SendIncidentAlert(created.ID, created.StartedAt, ep); err != nil {
				slog.Error("failed to send incident alert", "incident_id", created.ID, "error", err)
			}
		}()
	}
}

func (s *Service) notifyIncidentResolved(endpointID string, resolved Incident) {
	ep, err := s.endpointRepo.GetById(endpointID)
	if err != nil {
		slog.Error("failed to fetch endpoint for resolved alert", "endpoint_id", endpointID, "error", err)
		return
	}

	resolvedAt := time.Now()
	if resolved.ResolvedAt != nil {
		resolvedAt = *resolved.ResolvedAt
	}

	for _, a := range s.alertersForProject(ep.ProjectID) {
		a := a
		go func() {
			if err := a.SendResolvedAlert(resolved.ID, resolvedAt, ep); err != nil {
				slog.Error("failed to send resolved alert", "incident_id", resolved.ID, "error", err)
			}
		}()
	}
}
