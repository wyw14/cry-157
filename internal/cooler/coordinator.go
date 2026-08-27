package cooler

import (
	"context"
	"errors"
	"sync"
)

type Coordinator struct {
	worker    *ZoneWorker
	startGate <-chan struct{}
}

func NewCoordinator(worker *ZoneWorker, startGate <-chan struct{}) *Coordinator {
	return &Coordinator{worker: worker, startGate: startGate}
}

func (c *Coordinator) Process(ctx context.Context, zoneCodes []string, inlet float64) error {
	if len(zoneCodes) == 0 {
		return errors.New("cooler has no zones")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures []error
	for _, code := range zoneCodes {
		code := code
		// Add must happen before the goroutine starts, otherwise Wait can run
		// before any worker registers and return while the dampers have not
		// yet begun to move.
		wg.Add(1)
		go func() {
			defer wg.Done()
			if c.startGate != nil {
				select {
				case <-ctx.Done():
					return
				case <-c.startGate:
				}
			}
			if err := c.worker.Cool(ctx, code, inlet); err != nil {
				mu.Lock()
				failures = append(failures, err)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(failures) > 0 {
		return errors.Join(failures...)
	}
	return nil
}

func (c *Coordinator) WorkerStep() int64 {
	return c.worker.Step().Milliseconds()
}
