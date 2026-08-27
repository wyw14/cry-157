package journal

import (
	"sync"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/model"
)

type SampleStore struct {
	mu      sync.RWMutex
	samples map[uuid.UUID][]model.QualitySample
}

func NewSampleStore() *SampleStore {
	return &SampleStore{samples: make(map[uuid.UUID][]model.QualitySample)}
}

func (s *SampleStore) Put(sample model.QualitySample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples[sample.RunID] = append(s.samples[sample.RunID], sample.Clone())
}

func (s *SampleStore) ForRun(runID uuid.UUID) []model.QualitySample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := s.samples[runID]
	result := make([]model.QualitySample, 0, len(values))
	for _, sample := range values {
		result = append(result, sample.Clone())
	}
	return result
}

func (s *SampleStore) Accepted(runID uuid.UUID) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, sample := range s.samples[runID] {
		if sample.Accepted {
			count++
		}
	}
	return count
}
