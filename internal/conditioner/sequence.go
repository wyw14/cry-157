package conditioner

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-157/internal/formula"
	"github.com/wyw14/cry-157/internal/steam"
)

type Sequence struct {
	mu        sync.RWMutex
	starter   *Starter
	timer     *DwellTimer
	profile   formula.Profile
	startedAt time.Time
	paused    bool
	completed bool
}

func NewSequence(starter *Starter) *Sequence {
	return &Sequence{starter: starter}
}

func (s *Sequence) Start(profile formula.Profile, reading steam.Reading, now time.Time) error {
	if profile.Dwell <= 0 {
		return errors.New("conditioner dwell is required")
	}
	if err := s.starter.Start(reading, now); err != nil {
		return err
	}
	s.mu.Lock()
	s.profile = profile
	s.timer = NewDwellTimer(profile.Dwell)
	s.startedAt = now
	s.paused = false
	s.completed = false
	timer := s.timer
	s.mu.Unlock()
	timer.Start(now)
	return nil
}

func (s *Sequence) Wait(ctx context.Context) error {
	s.mu.RLock()
	timer := s.timer
	s.mu.RUnlock()
	if timer == nil {
		return errors.New("conditioner sequence has not started")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C():
		s.mu.Lock()
		s.completed = true
		s.mu.Unlock()
		return nil
	}
}

func (s *Sequence) Stop() {
	s.mu.Lock()
	if s.timer != nil {
		s.timer.Stop()
	}
	s.completed = false
	s.mu.Unlock()
	s.starter.Stop()
}
