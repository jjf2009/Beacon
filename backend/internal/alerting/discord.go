    package alerting
    
    import (
        "bytes"
        "encoding/json"
        "fmt"
        "net/http"
        "time"
    
        "github.com/jjf2009/beacon/backend/internal/endpoint"
    )
    
    type DiscordAlerter struct {
        webhookURL string
    }
    
    func NewDiscordAlerter(webhookURL string) *DiscordAlerter {
        return &DiscordAlerter{webhookURL: webhookURL}
    }
    
    type DiscordMessage struct {
        Content string         `json:"content"`
        Embeds  []DiscordEmbed `json:"embeds"`
    }
    
    type DiscordEmbed struct {
        Title       string `json:"title"`
        Description string `json:"description"`
        Color       int    `json:"color"`
    }
    
    func (d *DiscordAlerter) SendIncidentAlert(incidentID string, startedAt time.Time, ep endpoint.Endpoint) error {
        msg := DiscordMessage{
            Content: "🚨 **Incident Detected**",
            Embeds: []DiscordEmbed{
                {
                    Title:       fmt.Sprintf("Endpoint Down: %s", ep.Name),
                    Description: fmt.Sprintf("URL: %s\nStarted at: %s\nIncident ID: %s", ep.URL, startedAt.Format(time.RFC3339), incidentID),
                    Color:       16711680, // Red
                },
            },
        }
    
        return d.send(msg)
    }
    
    func (d *DiscordAlerter) SendResolvedAlert(incidentID string, resolvedAt time.Time, ep endpoint.Endpoint) error {
        msg := DiscordMessage{
            Content: "✅ **Incident Resolved**",
            Embeds: []DiscordEmbed{
                {
                    Title:       fmt.Sprintf("Endpoint Recovered: %s", ep.Name),
                    Description: fmt.Sprintf("URL: %s\nResolved at: %s\nIncident ID: %s", ep.URL, resolvedAt.Format(time.RFC3339), incidentID),
                    Color:       65280, // Green
                },
            },
        }

        return d.send(msg)
    }

    func (d *DiscordAlerter) send(msg DiscordMessage) error {
        if d.webhookURL == "" {
            return nil // no webhook configured; skip silently
        }

        body, err := json.Marshal(msg)
        if err != nil {
            return fmt.Errorf("failed to marshal discord message: %w", err)
        }

        return sendWithRetry(func() error {
            resp, err := http.Post(d.webhookURL, "application/json", bytes.NewReader(body))
            if err != nil {
                return err
            }
            defer resp.Body.Close()

            if resp.StatusCode >= 400 {
                return fmt.Errorf("discord webhook returned status %d", resp.StatusCode)
            }
            return nil
        }, 3)
    }