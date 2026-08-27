package grinder

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-157/internal/conveyor"
)

type Feeder struct {
	mu       sync.RWMutex
	line     *conveyor.LineLocks
	massKg   float64
	jammed   bool
	sequence uint64
}

func NewFeeder(line *conveyor.LineLocks) *Feeder {
	return &Feeder{line: line}
}

func (f *Feeder) Feed(mass float64, afterFirst func()) error {
	if mass <= 0 {
		return errors.New("feed mass must be positive")
	}
	var result error
	f.line.Feed(afterFirst, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.jammed {
			result = errors.New("grinder feeder is jammed")
			return
		}
		f.massKg += mass
		f.sequence++
	})
	return result
}

func (f *Feeder) MarkJam() {
	f.mu.Lock()
	f.jammed = true
	f.sequence++
	f.mu.Unlock()
}

func (f *Feeder) ClearJam(afterFirst func()) {
	f.line.RecoverJam(afterFirst, func() {
		f.mu.Lock()
		f.jammed = false
		f.sequence++
		f.mu.Unlock()
	})
}

func (f *Feeder) Snapshot() (float64, bool, uint64) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.massKg, f.jammed, f.sequence
}
