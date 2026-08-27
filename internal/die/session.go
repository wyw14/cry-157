package die

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrBusy = errors.New("die busy")

type Session struct {
	ID        uuid.UUID
	DieCode   string
	RunID     uuid.UUID
	StartedAt time.Time
	Released  time.Time
}

type Sessions struct {
	mu      sync.Mutex
	active  map[string]Session
	history []Session
}

func NewSessions() *Sessions {
	return &Sessions{active: make(map[string]Session)}
}

func (s *Sessions) Acquire(dieCode string, runID uuid.UUID, now time.Time) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.active[dieCode]; ok {
		return Session{}, fmt.Errorf("acquire %s: %v", dieCode, ErrBusy)
	}
	session := Session{ID: uuid.New(), DieCode: dieCode, RunID: runID, StartedAt: now}
	s.active[dieCode] = session
	return session, nil
}

func (s *Sessions) Release(id uuid.UUID, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for code, session := range s.active {
		if session.ID == id {
			session.Released = now
			delete(s.active, code)
			s.history = append(s.history, session)
			return nil
		}
	}
	return errors.New("die session not found")
}

func (s *Sessions) Active() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]Session, 0, len(s.active))
	for _, session := range s.active {
		result = append(result, session)
	}
	return result
}

func (s *Sessions) History() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Session(nil), s.history...)
}
