package run

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
)

type Advancer struct {
	states  *StateStore
	journal *journal.Store
}

func NewAdvancer(states *StateStore, events *journal.Store) *Advancer {
	return &Advancer{states: states, journal: events}
}

func (a *Advancer) Move(runID uuid.UUID, next model.RunState, now time.Time) error {
	value, err := a.states.Get(runID)
	if err != nil {
		return err
	}
	before := value.Snapshot().State
	if err = value.Advance(next, now); err != nil {
		return err
	}
	event, err := journal.NewEvent(runID, "state_changed", "run", uint64(a.journal.Count()+1), map[string]string{"from": string(before), "to": string(next)}, now)
	if err != nil {
		return err
	}
	if err = a.journal.Append(event); err != nil {
		value.Fail(fmt.Errorf("persist transition: %w", err), now)
		return err
	}
	return nil
}

func (a *Advancer) Fail(runID uuid.UUID, component string, failure error, now time.Time) error {
	if err := a.states.Fail(runID, failure, now); err != nil {
		return err
	}
	return a.journal.Append(journal.NewFailure(runID, component, uint64(a.journal.Count()+1), failure, now))
}
