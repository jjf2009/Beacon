    package alerting

    import (
        "fmt"
        "time"

        "github.com/jjf2009/beacon/backend/internal/endpoint"
    )

    // Alerter defines the contract for sending incident notifications.
    // Any channel (Discord, Email, Slack) can implement this interface.
    type Alerter interface {
        SendIncidentAlert(incidentID string, startedAt time.Time, ep endpoint.Endpoint) error
        SendResolvedAlert(incidentID string, resolvedAt time.Time, ep endpoint.Endpoint) error
    }

    // sendWithRetry is a higher-order function: it takes another function (fn)
    // and retries it up to maxAttempts times with linear backoff (2s, 4s, 6s...).
    func sendWithRetry(fn func() error, maxAttempts int) error {
        var err error
        for i := 1; i <= maxAttempts; i++ {
            err = fn()
            if err == nil {
                return nil // success!
            }

            // Don't sleep after the last failed attempt
            if i < maxAttempts {
                time.Sleep(time.Duration(i*2) * time.Second)
            }
        }

        return fmt.Errorf("failed after %d attempts: %w", maxAttempts, err)
    }

