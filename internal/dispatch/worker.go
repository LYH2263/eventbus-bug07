package dispatch

import (
	"context"
	"sync"
)

// WorkerPool runs delivery jobs with bounded concurrency.
type WorkerPool struct {
	sem chan struct{}
	wg  sync.WaitGroup
}

func NewWorkerPool(n int) *WorkerPool {
	if n < 1 {
		n = 1
	}
	return &WorkerPool{sem: make(chan struct{}, n)}
}

func (p *WorkerPool) Run(ctx context.Context, fn func() error) error {
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		// Cancelled while waiting for a worker slot: do not deliver.
		return ctx.Err()
	}
	defer func() { <-p.sem }()
	// Re-check after acquiring the slot: a cancellation that arrived while
	// we were blocked on the handler above (or concurrently) must still
	// short-circuit before invoking the handler.
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn()
}
