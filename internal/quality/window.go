package quality

import (
	"errors"
	"sync"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
)

type Limits struct {
	ProteinMin  float64
	ProteinMax  float64
	MoistureMin float64
	MoistureMax float64
}

type Window struct {
	mu      sync.RWMutex
	runID   uuid.UUID
	limits  Limits
	store   *journal.SampleStore
	samples []model.QualitySample
}

func NewWindow(runID uuid.UUID, limits Limits, store *journal.SampleStore) *Window {
	return &Window{runID: runID, limits: limits, store: store}
}

func (w *Window) Add(sample model.QualitySample) (model.QualitySample, error) {
	if sample.RunID != w.runID {
		return model.QualitySample{}, errors.New("quality sample belongs to another run")
	}
	protein, proteinOK := sample.Values["protein"]
	moisture, moistureOK := sample.Values["moisture"]
	if !proteinOK || !moistureOK {
		return model.QualitySample{}, errors.New("quality sample lacks protein or moisture")
	}
	sample.Accepted = protein >= w.limits.ProteinMin && protein <= w.limits.ProteinMax && moisture >= w.limits.MoistureMin && moisture <= w.limits.MoistureMax
	if !sample.Accepted {
		sample.Reason = "quality limits exceeded"
	}
	sample = sample.Clone()
	w.mu.Lock()
	w.samples = append(w.samples, sample)
	w.mu.Unlock()
	w.store.Put(sample)
	return sample.Clone(), nil
}

func (w *Window) Samples() []model.QualitySample {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]model.QualitySample, 0, len(w.samples))
	for _, sample := range w.samples {
		result = append(result, sample.Clone())
	}
	return result
}

func (w *Window) Ready(minimum int) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if len(w.samples) < minimum {
		return false
	}
	for _, sample := range w.samples[len(w.samples)-minimum:] {
		if !sample.Accepted {
			return false
		}
	}
	return true
}
