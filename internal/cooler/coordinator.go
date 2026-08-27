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
	wg.Add(len(zoneCodes))
	for _, code := range zoneCodes {
		code := code
		go func() {
			defer wg.Done()
			if c.startGate != nil {
				select {
				case <-ctx.Done():
					mu.Lock()
					failures = append(failures, ctx.Err())
					mu.Unlock()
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
