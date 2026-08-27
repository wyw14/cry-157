package grinder

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type Worker struct {
	controller *Controller
	heartbeats atomic.Uint64
	mu         sync.Mutex
	cancel     context.CancelFunc
	done       chan struct{}
}

func NewWorker(controller *Controller) *Worker {
	return &Worker{controller: controller}
}

func (w *Worker) Start(ctx context.Context, interval time.Duration) error {
	if err := w.controller.Start(time.Now()); err != nil {
		return err
	}
	w.mu.Lock()
	if w.cancel != nil {
		w.mu.Unlock()
		return nil
	}
	workerCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	w.done = make(chan struct{})
	done := w.done
	w.mu.Unlock()
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-workerCtx.Done():
				w.controller.Stop(time.Now())
				return
			case <-ticker.C:
				w.heartbeats.Add(1)
			}
		}
	}()
	return nil
}

func (w *Worker) Stop() {
	w.mu.Lock()
	cancel, done := w.cancel, w.done
	w.cancel = nil
	w.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

func (w *Worker) Heartbeats() uint64 {
	return w.heartbeats.Load()
}
