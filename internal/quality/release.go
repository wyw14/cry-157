package quality

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/journal"
)

type Release struct {
	mu       sync.RWMutex
	window   *Window
	journal  *journal.Store
	released bool
	at       time.Time
}

func NewRelease(window *Window, store *journal.Store) *Release {
	return &Release{window: window, journal: store}
}

func (r *Release) Approve(runID uuid.UUID, minimum int, now time.Time) error {
	if !r.window.Ready(minimum) {
		return errors.New("quality evidence is incomplete")
	}
	event, err := journal.NewEvent(runID, "quality_released", "quality", uint64(r.journal.Count()+1), map[string]any{"samples": len(r.window.Samples())}, now)
	if err != nil {
		return err
	}
	if err = r.journal.Append(event); err != nil {
		return err
	}
	r.mu.Lock()
	r.released = true
	r.at = now
	r.mu.Unlock()
	return nil
}

func (r *Release) Snapshot() (bool, time.Time) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.released, r.at
}
