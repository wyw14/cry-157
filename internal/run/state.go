package run

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/model"
)

type StateStore struct {
	mu   sync.RWMutex
	runs map[uuid.UUID]*model.Run
}

func NewStateStore() *StateStore {
	return &StateStore{runs: make(map[uuid.UUID]*model.Run)}
}

func (s *StateStore) Add(value *model.Run) error {
	if value == nil || value.ID == uuid.Nil {
		return errors.New("run identity is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.runs[value.ID]; exists {
		return errors.New("run already exists")
	}
	s.runs[value.ID] = value
	return nil
}

func (s *StateStore) Get(id uuid.UUID) (*model.Run, error) {
	s.mu.RLock()
	value, ok := s.runs[id]
	s.mu.RUnlock()
	if !ok {
		return nil, errors.New("run not found")
	}
	return value, nil
}

func (s *StateStore) List() []model.Run {
	s.mu.RLock()
	result := make([]model.Run, 0, len(s.runs))
	for _, value := range s.runs {
		result = append(result, value.Snapshot())
	}
	s.mu.RUnlock()
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}

func (s *StateStore) Fail(id uuid.UUID, failure error, now time.Time) error {
	value, err := s.Get(id)
	if err != nil {
		return err
	}
	value.Fail(failure, now)
	return nil
}

func (s *StateStore) ActiveCount() int {
	count := 0
	for _, value := range s.List() {
		if !value.Terminal() {
			count++
		}
	}
	return count
}
