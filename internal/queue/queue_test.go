package queue

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"
)

type renewBackend struct {
	mu         sync.Mutex
	job        Job
	claims     int
	renewCalls int
	done       bool
}

func (b *renewBackend) Enqueue(context.Context, string) error {
	return nil
}

func (b *renewBackend) Claim(context.Context, string, time.Duration) (Job, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.claims > 0 || b.done {
		return Job{}, ErrNoJob
	}
	b.claims++
	return b.job, nil
}

func (b *renewBackend) Complete(context.Context, Job) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.done = true
	return nil
}

func (b *renewBackend) Retry(context.Context, Job, error, time.Duration, bool) error {
	return nil
}

func (b *renewBackend) Renew(context.Context, Job, time.Duration) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.renewCalls++
	return nil
}

func (b *renewBackend) Ready(context.Context) error {
	return nil
}

func TestWorkerPoolRenewsLeaseDuringLongRunningJobs(t *testing.T) {
	backend := &renewBackend{
		job: Job{ID: 1, RequestID: "req-1", Attempts: 1, MaxAttempts: 3},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool := NewWorkerPool(logger, backend, func(ctx context.Context, requestID string) error {
		if requestID != "req-1" {
			t.Fatalf("unexpected request id %q", requestID)
		}
		time.Sleep(80 * time.Millisecond)
		return nil
	}, Config{
		Workers:       1,
		LeaseDuration: 60 * time.Millisecond,
		LeaseRenewal:  10 * time.Millisecond,
		PollInterval:  5 * time.Millisecond,
	})

	ctx, cancel := context.WithCancel(context.Background())
	wg := pool.Start(ctx)
	time.Sleep(120 * time.Millisecond)
	cancel()
	wg.Wait()

	backend.mu.Lock()
	defer backend.mu.Unlock()
	if backend.renewCalls == 0 {
		t.Fatal("expected at least one lease renewal call")
	}
	if !backend.done {
		t.Fatal("expected job to complete")
	}
}
