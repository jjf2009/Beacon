    package alerting

    import (
        "fmt"
        "time"

        "github.com/jjf2009/beacon/backend/internal/endpoint"
    )


    type Alerter interface {
        SendIncidentAlert(incidentID string, startedAt time.Time, ep endpoint.Endpoint) error
        SendResolvedAlert(incidentID string, resolvedAt time.Time, ep endpoint.Endpoint) error
    }


    func sendWithRetry(fn func() error, maxAttempts int) error {
        var err error
        for i := 1; i <= maxAttempts; i++ {
            err = fn()
            if err == nil {
                return nil // success!
            }

            if i < maxAttempts {
                time.Sleep(time.Duration(i*2) * time.Second)
            }
        }

        return fmt.Errorf("failed after %d attempts: %w", maxAttempts, err)
    }

