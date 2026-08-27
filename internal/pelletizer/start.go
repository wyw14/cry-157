package pelletizer

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/die"
)

type Starter struct {
	mu      sync.Mutex
	dies    *die.Sessions
	control *Controller
	session die.Session
	retries int
}

func NewStarter(dies *die.Sessions, control *Controller) *Starter {
	return &Starter{dies: dies, control: control}
}

func (s *Starter) Start(runID uuid.UUID, settings Settings, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session.ID != uuid.Nil {
		return errors.New("pelletizer session is already active")
	}
	session, err := s.dies.Acquire(settings.DieCode, runID, now)
	if err != nil {
		return err
	}
	if err = s.control.Configure(settings, now); err != nil {
		s.dies.Release(session.ID, now)
		return err
	}
	if err = s.control.Start(now); err != nil {
		s.dies.Release(session.ID, now)
		return err
	}
	s.session = session
	return nil
}

func (s *Starter) Stop(now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.control.Stop(now)
	if s.session.ID == uuid.Nil {
		return nil
	}
	err := s.dies.Release(s.session.ID, now)
	s.session = die.Session{}
	return err
}

func (s *Starter) RetryCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.retries
}

func (s *Starter) RecordRetry() {
	s.mu.Lock()
	s.retries++
	s.mu.Unlock()
}
