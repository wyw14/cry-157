package run

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/conveyor"
)

type EmergencyStop struct {
	mu       sync.Mutex
	advancer *Advancer
	locks    *conveyor.LineLocks
	stops    map[uuid.UUID]time.Time
}

func NewEmergencyStop(advancer *Advancer, locks *conveyor.LineLocks) *EmergencyStop {
	return &EmergencyStop{advancer: advancer, locks: locks, stops: make(map[uuid.UUID]time.Time)}
}

func (e *EmergencyStop) Stop(runID uuid.UUID, reason string, now time.Time) error {
	if reason == "" {
		return errors.New("emergency reason is required")
	}
	var result error
	e.locks.Emergency(func() {
		result = e.advancer.Fail(runID, "emergency", errors.New(reason), now)
	})
	if result != nil {
		return result
	}
	e.mu.Lock()
	e.stops[runID] = now
	e.mu.Unlock()
	return nil
}

func (e *EmergencyStop) Count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.stops)
}
