package screen

import (
	"context"
	"sync"

	"github.com/wyw14/cry-157/internal/conveyor"
)

type Controller struct {
	mu       sync.Mutex
	sensor   *Sensor
	gate     *conveyor.ReturnGate
	cancel   context.CancelFunc
	done     chan struct{}
	rejected float64
}

func NewController(sensor *Sensor, gate *conveyor.ReturnGate) *Controller {
	return &Controller{sensor: sensor, gate: gate}
}

func (c *Controller) Start(ctx context.Context) {
	c.mu.Lock()
	if c.cancel != nil {
		c.mu.Unlock()
		return
	}
	workerCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	c.done = make(chan struct{})
	done := c.done
	c.mu.Unlock()
	go func() {
		defer close(done)
		for {
			select {
			case <-workerCtx.Done():
				return
			case event := <-c.sensor.Events():
				c.mu.Lock()
				c.rejected += event.MassKg
				c.mu.Unlock()
				c.gate.Open(event.Reason)
			}
		}
	}()
}

func (c *Controller) Shutdown() {
	c.mu.Lock()
	cancel, done := c.cancel, c.done
	c.cancel = nil
	c.mu.Unlock()
	close(c.sensor.events)
	if cancel != nil {
		cancel()
		<-done
	}
	c.gate.Close()
}

func (c *Controller) RejectedMass() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rejected
}

func (c *Controller) SensorCode() string {
	return c.sensor.Code()
}
