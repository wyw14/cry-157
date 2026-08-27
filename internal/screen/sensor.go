package screen

import (
	"errors"
	"sync"
	"time"
)

var ErrSensorStopped = errors.New("screen sensor stopped")

type RejectEvent struct {
	MassKg float64
	At     time.Time
	Reason string
	Sensor string
}

type Sensor struct {
	mu      sync.RWMutex
	code    string
	events  chan RejectEvent
	stop    chan struct{}
	stopped bool
	once    sync.Once
}

func NewSensor(code string, buffer int) *Sensor {
	return &Sensor{code: code, events: make(chan RejectEvent, buffer), stop: make(chan struct{})}
}

func (s *Sensor) Publish(mass float64, reason string, at time.Time) error {
	if mass <= 0 {
		return errors.New("reject mass must be positive")
	}
	s.mu.RLock()
	stopped := s.stopped
	s.mu.RUnlock()
	if stopped {
		return ErrSensorStopped
	}
	select {
	case <-s.stop:
		return ErrSensorStopped
	case s.events <- RejectEvent{MassKg: mass, Reason: reason, Sensor: s.code, At: at}:
		return nil
	}
}

func (s *Sensor) Events() <-chan RejectEvent {
	return s.events
}

func (s *Sensor) Stop() {
	s.once.Do(func() {
		s.mu.Lock()
		s.stopped = true
		close(s.stop)
		s.mu.Unlock()
	})
}

func (s *Sensor) Code() string {
	return s.code
}
