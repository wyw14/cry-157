package grinder

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-157/internal/model"
)

type Controller struct {
	mu       sync.RWMutex
	status   model.EquipmentStatus
	targetHz float64
	load     float64
}

func NewController(now time.Time) *Controller {
	return &Controller{status: model.EquipmentStatus{Code: "grinder", State: model.EquipmentReady, UpdatedAt: now}, targetHz: 45}
}

func (c *Controller) Configure(targetHz float64) error {
	if targetHz < 20 || targetHz > 60 {
		return errors.New("grinder frequency is outside range")
	}
	c.mu.Lock()
	c.targetHz = targetHz
	c.status.Sequence++
	c.mu.Unlock()
	return nil
}

func (c *Controller) Start(now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status.State == model.EquipmentFaulted {
		return errors.New("grinder is faulted")
	}
	c.status.State = model.EquipmentRunning
	c.status.UpdatedAt = now
	c.status.Sequence++
	return nil
}

func (c *Controller) Stop(now time.Time) {
	c.mu.Lock()
	c.status.State = model.EquipmentReady
	c.status.UpdatedAt = now
	c.status.Sequence++
	c.load = 0
	c.mu.Unlock()
}

func (c *Controller) SetLoad(load float64, now time.Time) error {
	if load < 0 || load > 1.2 {
		return errors.New("grinder load is outside range")
	}
	c.mu.Lock()
	c.load = load
	c.status.UpdatedAt = now
	c.status.Sequence++
	c.mu.Unlock()
	return nil
}

func (c *Controller) Snapshot() (model.EquipmentStatus, float64, float64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.status, c.targetHz, c.load
}
