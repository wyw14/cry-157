package steam

import (
	"errors"
	"sync"
	"time"
)

type ValveState string

const (
	ValveClosed  ValveState = "closed"
	ValveOpening ValveState = "opening"
	ValveOpen    ValveState = "open"
	ValveClosing ValveState = "closing"
)

type Valve struct {
	mu       sync.RWMutex
	state    ValveState
	position float64
	changed  time.Time
	sequence uint64
}

func NewValve(now time.Time) *Valve {
	return &Valve{state: ValveClosed, changed: now}
}

func (v *Valve) Set(position float64, now time.Time) error {
	if position < 0 || position > 100 {
		return errors.New("steam valve position is outside range")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if position > v.position {
		v.state = ValveOpening
	} else if position < v.position {
		v.state = ValveClosing
	}
	v.position = position
	if position == 0 {
		v.state = ValveClosed
	} else {
		v.state = ValveOpen
	}
	v.changed = now
	v.sequence++
	return nil
}

func (v *Valve) Snapshot() (ValveState, float64, time.Time, uint64) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.state, v.position, v.changed, v.sequence
}

func (v *Valve) Close(now time.Time) {
	v.mu.Lock()
	v.state = ValveClosed
	v.position = 0
	v.changed = now
	v.sequence++
	v.mu.Unlock()
}
