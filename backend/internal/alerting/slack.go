package alerting

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jjf2009/beacon/backend/internal/endpoint"
)

type SlackAlerter struct {
	webhookURL string
}

func NewSlackAlerter(webhookURL string) *SlackAlerter {
	return &SlackAlerter{webhookURL: webhookURL}
}

type SlackMessage struct {
	Text string `json:"text"`
}

func (s *SlackAlerter) SendIncidentAlert(incidentID string, startedAt time.Time, ep endpoint.Endpoint) error {
	msg := SlackMessage{
		Text: fmt.Sprintf("🚨 *Incident Detected*\nEndpoint Down: *%s*\nURL: %s\nStarted at: %s\nIncident ID: %s",
			ep.Name, ep.URL, startedAt.Format(time.RFC3339), incidentID),
	}
	return s.send(msg)
}

func (s *SlackAlerter) SendResolvedAlert(incidentID string, resolvedAt time.Time, ep endpoint.Endpoint) error {
	msg := SlackMessage{
		Text: fmt.Sprintf("✅ *Incident Resolved*\nEndpoint Recovered: *%s*\nURL: %s\nResolved at: %s\nIncident ID: %s",
			ep.Name, ep.URL, resolvedAt.Format(time.RFC3339), incidentID),
	}
	return s.send(msg)
}

func (s *SlackAlerter) send(msg SlackMessage) error {
	if s.webhookURL == "" {
		return nil
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal slack message: %w", err)
	}

	return sendWithRetry(func() error {
		resp, err := http.Post(s.webhookURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			return fmt.Errorf("slack webhook returned status %d", resp.StatusCode)
		}
		return nil
	}, 3)
}
