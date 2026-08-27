package pelletizer

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-157/internal/model"
)

type Controller struct {
	mu       sync.RWMutex
	status   model.EquipmentStatus
	settings Settings
	produced float64
}

func NewController(now time.Time) *Controller {
	return &Controller{status: model.EquipmentStatus{Code: "pelletizer", State: model.EquipmentReady, UpdatedAt: now}}
}

func (c *Controller) Configure(settings Settings, now time.Time) error {
	if err := settings.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.status.State == model.EquipmentRunning {
		c.mu.Unlock()
		return errors.New("cannot configure running pelletizer")
	}
	c.settings = settings.Normalize()
	c.status.UpdatedAt = now
	c.status.Sequence++
	c.mu.Unlock()
	return nil
}

func (c *Controller) Start(now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.settings.Validate(); err != nil {
		return err
	}
	c.status.State = model.EquipmentRunning
	c.status.UpdatedAt = now
	c.status.Sequence++
	return nil
}

func (c *Controller) Produce(mass float64, now time.Time) error {
	if mass <= 0 {
		return errors.New("pellet mass must be positive")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status.State != model.EquipmentRunning {
		return errors.New("pelletizer is not running")
	}
	c.produced += mass
	c.status.UpdatedAt = now
	c.status.Sequence++
	return nil
}

func (c *Controller) Stop(now time.Time) {
	c.mu.Lock()
	c.status.State = model.EquipmentReady
	c.status.UpdatedAt = now
	c.status.Sequence++
	c.mu.Unlock()
}

func (c *Controller) Snapshot() (model.EquipmentStatus, Settings, float64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.status, c.settings, c.produced
}
