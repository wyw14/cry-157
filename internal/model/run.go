package model

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type RunState string

const (
	StatePreparing    RunState = "preparing"
	StateGrinding     RunState = "grinding"
	StateConditioning RunState = "conditioning"
	StatePelleting    RunState = "pelleting"
	StateCooling      RunState = "cooling"
	StateScreening    RunState = "screening"
	StateComplete     RunState = "complete"
	StateFailed       RunState = "failed"
	StateStopped      RunState = "stopped"
)

var transitions = map[RunState]map[RunState]bool{
	StatePreparing:    {StateGrinding: true, StateFailed: true, StateStopped: true},
	StateGrinding:     {StateConditioning: true, StateFailed: true, StateStopped: true},
	StateConditioning: {StatePelleting: true, StateFailed: true, StateStopped: true},
	StatePelleting:    {StateCooling: true, StateFailed: true, StateStopped: true},
	StateCooling:      {StateScreening: true, StateFailed: true, StateStopped: true},
	StateScreening:    {StateComplete: true, StateFailed: true, StateStopped: true},
	StateComplete:     {},
	StateFailed:       {},
	StateStopped:      {},
}

type Run struct {
	mu        *sync.RWMutex
	ID        uuid.UUID
	FormulaID string
	State     RunState
	CreatedAt time.Time
	UpdatedAt time.Time
	Failure   string
	Revision  uuid.UUID
}

func NewRun(formulaID string, now time.Time) *Run {
	return &Run{mu: &sync.RWMutex{}, ID: uuid.New(), FormulaID: formulaID, State: StatePreparing, CreatedAt: now, UpdatedAt: now, Revision: uuid.New()}
}

func (r *Run) Advance(next RunState, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !transitions[r.State][next] {
		return errors.New("invalid run state transition")
	}
	r.State = next
	r.UpdatedAt = now
	r.Revision = uuid.New()
	return nil
}

func (r *Run) Fail(err error, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.State = StateFailed
	r.UpdatedAt = now
	if err != nil {
		r.Failure = err.Error()
	}
	r.Revision = uuid.New()
}

func (r *Run) Snapshot() Run {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return Run{mu: &sync.RWMutex{}, ID: r.ID, FormulaID: r.FormulaID, State: r.State, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, Failure: r.Failure, Revision: r.Revision}
}

func (r *Run) Terminal() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.State == StateComplete || r.State == StateFailed || r.State == StateStopped
}
