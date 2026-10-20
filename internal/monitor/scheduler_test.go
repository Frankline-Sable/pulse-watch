package monitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSchedulerRunsRepeatedly(t *testing.T) {
	var checks atomic.Int32

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			checks.Add(1)
			w.WriteHeader(http.StatusOK)
		}),
	)
	defer server.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		200*time.Millisecond,
	)
	defer cancel()

	scheduler := Scheduler{
		Client:      &http.Client{Timeout: time.Second},
		Websites:    []string{server.URL},
		WorkerCount: 1,
		Interval:    30 * time.Millisecond,
	}

	err := scheduler.Run(ctx)

	if err != context.DeadlineExceeded {
		t.Errorf("expected deadline exceeded, got %v", err)
	}

	if checks.Load() < 2 {
		t.Errorf(
			"expected multiple checks, got %d",
			checks.Load(),
		)
	}
}
