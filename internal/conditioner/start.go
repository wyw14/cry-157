package conditioner

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-157/internal/steam"
)

type Starter struct {
	mu        sync.RWMutex
	regulator *steam.Regulator
	running   bool
	reading   steam.Reading
	position  float64
}

func NewStarter(regulator *steam.Regulator) *Starter {
	return &Starter{regulator: regulator}
}

func (s *Starter) Start(reading steam.Reading, now time.Time) error {
	if err := steam.Inspect(reading); err != nil {
		if code := steam.FaultCode(err); code != "" {
			return fmt.Errorf("%s: %w", code, err)
		}
		return err
	}
	position, err := s.regulator.Adjust(reading, now)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.running = true
	s.reading = reading
	s.position = position
	s.mu.Unlock()
	return nil
}

func (s *Starter) Stop() {
	s.mu.Lock()
	s.running = false
	s.position = 0
	s.mu.Unlock()
}
