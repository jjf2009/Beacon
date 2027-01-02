package checker

import (
	"context"
	"net/http"
	"time"

	"github.com/jjf2009/beacon/backend/internal/metrics"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type CheckResult struct {
	Status       string    `json:"status"`
	StatusCode   int       `json:"status_code"`
	ResponseTime int64     `json:"response_time_ms"`
	Error        string    `json:"error,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
}

func Check(url string) CheckResult {
	_, span := otel.Tracer("beacon/checker").Start(context.Background(), "checker.Check")
	defer span.End()
	span.SetAttributes(attribute.String("http.url", url))

	// custom client with timeout — never use http.Get() directly,
	// it has no timeout and will hang forever if the server doesn't respond
	client := &http.Client{Timeout: 10 * time.Second}

	// record time before request so we can measure how long it takes
	start := time.Now()

	resp, err := client.Get(url)

	// calculate how many milliseconds the request took
	responseTime := time.Since(start).Milliseconds()

	// network-level failure: DNS error, connection refused, timeout, etc.
	// no HTTP response at all — status code is 0
	if err != nil {
		metrics.RecordCheck("down", float64(responseTime))
		span.SetAttributes(
			attribute.String("check.status", "down"),
			attribute.Int64("check.response_time_ms", responseTime),
			attribute.String("error", err.Error()),
		)
		return CheckResult{
			Status:       "down",
			StatusCode:   0,
			ResponseTime: responseTime,
			Error:        err.Error(), // convert error interface to string
			CheckedAt:    time.Now(),
		}
	}
	defer resp.Body.Close()

	// HTTP error: server responded but with a failure status code (4xx, 5xx)
	if resp.StatusCode >= 400 {
		metrics.RecordCheck("down", float64(responseTime))
		span.SetAttributes(
			attribute.String("check.status", "down"),
			attribute.Int("http.status_code", resp.StatusCode),
			attribute.Int64("check.response_time_ms", responseTime),
		)
		return CheckResult{
			Status:       "down",
			StatusCode:   resp.StatusCode,
			ResponseTime: responseTime,
			CheckedAt:    time.Now(),
		}
	}

	// success: server responded with 2xx or 3xx
	metrics.RecordCheck("up", float64(responseTime))
	span.SetAttributes(
		attribute.String("check.status", "up"),
		attribute.Int("http.status_code", resp.StatusCode),
		attribute.Int64("check.response_time_ms", responseTime),
	)
	return CheckResult{
		Status:       "up",
		StatusCode:   resp.StatusCode,
		ResponseTime: responseTime,
		CheckedAt:    time.Now(),
	}
}
