package alerting

import (
	"errors"
	"testing"
)

func TestSendWithRetry_SuccessFirstAttempt(t *testing.T) {
	calls := 0
	err := sendWithRetry(func() error {
		calls++
		return nil
	}, 3)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestSendWithRetry_AllAttemptsFail(t *testing.T) {
	calls := 0
	err := sendWithRetry(func() error {
		calls++
		return errors.New("webhook down")
	}, 2)

	if err == nil {
		t.Fatal("expected error after all retries failed, got nil")
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}
