package run

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Result struct {
	RunID      uuid.UUID `json:"run_id"`
	Success    bool      `json:"success"`
	Message    string    `json:"message"`
	FinishedAt time.Time `json:"finished_at"`
	ProofBytes int       `json:"proof_bytes"`
}

type ResultStore struct {
	mu      sync.RWMutex
	results map[uuid.UUID]Result
}

func NewResultStore() *ResultStore {
	return &ResultStore{results: make(map[uuid.UUID]Result)}
}

func (s *ResultStore) Put(result Result) {
	s.mu.Lock()
	s.results[result.RunID] = result
	s.mu.Unlock()
}

func (s *ResultStore) List() []Result {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Result, 0, len(s.results))
	for _, value := range s.results {
		values = append(values, value)
	}
	return values
}
