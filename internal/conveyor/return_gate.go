package conveyor

import (
	"errors"
	"sync"
)

type ReturnGate struct {
	mu       sync.RWMutex
	open     bool
	reason   string
	sequence uint64
}

func NewReturnGate() *ReturnGate {
	return &ReturnGate{}
}

func (g *ReturnGate) Open(reason string) error {
	if reason == "" {
		return errors.New("return gate reason is required")
	}
	g.mu.Lock()
	g.open = true
	g.reason = reason
	g.sequence++
	g.mu.Unlock()
	return nil
}

func (g *ReturnGate) Close() {
	g.mu.Lock()
	g.open = false
	g.reason = ""
	g.sequence++
	g.mu.Unlock()
}

func (g *ReturnGate) Snapshot() (bool, string, uint64) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.open, g.reason, g.sequence
}

func (g *ReturnGate) EnsureClosed() error {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.open {
		return errors.New("return gate remains open")
	}
	return nil
}
