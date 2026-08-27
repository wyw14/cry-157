package formula

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-157/internal/model"
)

type Catalog struct {
	mu       sync.RWMutex
	formulas map[string]model.Formula
}

func NewCatalog(initial ...model.Formula) (*Catalog, error) {
	catalog := &Catalog{formulas: make(map[string]model.Formula)}
	for _, value := range initial {
		if err := catalog.Put(value); err != nil {
			return nil, err
		}
	}
	return catalog, nil
}

func (c *Catalog) Put(value model.Formula) error {
	if err := value.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	c.formulas[value.ID] = value.Clone()
	c.mu.Unlock()
	return nil
}

func (c *Catalog) Get(id string) (model.Formula, error) {
	c.mu.RLock()
	value, ok := c.formulas[id]
	c.mu.RUnlock()
	if !ok {
		return model.Formula{}, errors.New("formula not found")
	}
	return value.Clone(), nil
}

func (c *Catalog) List() []model.Formula {
	c.mu.RLock()
	result := make([]model.Formula, 0, len(c.formulas))
	for _, value := range c.formulas {
		result = append(result, value.Clone())
	}
	c.mu.RUnlock()
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
