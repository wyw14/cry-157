package grinder

import (
	"errors"
	"sync"
	"time"
)

type Cleanup struct {
	mu       sync.Mutex
	running  bool
	lastStop time.Time
	failure  error
}

func NewCleanup() *Cleanup {
	return &Cleanup{running: true}
}

func (c *Cleanup) Stop(now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.running = false
	c.lastStop = now
	return c.failure
}

func (c *Cleanup) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		return errors.New("cleanup fan is already running")
	}
	c.running = true
	c.failure = nil
	return nil
}

func (c *Cleanup) Snapshot() (bool, time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running, c.lastStop, c.failure
}
