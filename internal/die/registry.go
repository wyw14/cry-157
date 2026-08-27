package die

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Spec struct {
	Code      string    `json:"code"`
	HoleMM    float64   `json:"hole_mm"`
	OpenArea  float64   `json:"open_area"`
	Installed bool      `json:"installed"`
	Revision  uuid.UUID `json:"revision"`
	Inspected time.Time `json:"inspected"`
}

type Registry struct {
	mu    sync.RWMutex
	items map[string]Spec
}

func NewRegistry(specs ...Spec) (*Registry, error) {
	registry := &Registry{items: make(map[string]Spec)}
	for _, spec := range specs {
		if err := registry.Put(spec); err != nil {
			return nil, err
		}
	}
	return registry, nil
}

func (r *Registry) Put(spec Spec) error {
	if spec.Code == "" || spec.HoleMM <= 0 || spec.OpenArea <= 0 {
		return errors.New("invalid die specification")
	}
	if spec.Revision == uuid.Nil {
		spec.Revision = uuid.New()
	}
	r.mu.Lock()
	r.items[spec.Code] = spec
	r.mu.Unlock()
	return nil
}

func (r *Registry) Get(code string) (Spec, error) {
	r.mu.RLock()
	spec, ok := r.items[code]
	r.mu.RUnlock()
	if !ok {
		return Spec{}, errors.New("die is not registered")
	}
	return spec, nil
}

func (r *Registry) List() []Spec {
	r.mu.RLock()
	result := make([]Spec, 0, len(r.items))
	for _, spec := range r.items {
		result = append(result, spec)
	}
	r.mu.RUnlock()
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result
}
