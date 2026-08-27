package cooler

import (
	"context"
	"errors"
	"time"
)

type ZoneWorker struct {
	zones *Zones
	step  time.Duration
}

func NewZoneWorker(zones *Zones, step time.Duration) *ZoneWorker {
	return &ZoneWorker{zones: zones, step: step}
}

func (w *ZoneWorker) Cool(ctx context.Context, code string, inlet float64) error {
	if inlet < 35 {
		return errors.New("cooler inlet is below outlet target")
	}
	current := inlet
	for current > 35 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.step):
			current -= 12
			if current < 35 {
				current = 35
			}
			fan := 40 + (current-35)*0.8
			if fan > 100 {
				fan = 100
			}
			if err := w.zones.Update(code, inlet, current, fan, time.Now()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *ZoneWorker) Step() time.Duration {
	return w.step
}
