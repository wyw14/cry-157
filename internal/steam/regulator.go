package steam

import (
	"errors"
	"math"
	"sync"
	"time"
)

type Regulator struct {
	mu       sync.Mutex
	valve    *Valve
	target   float64
	integral float64
	last     time.Time
}

func NewRegulator(valve *Valve, target float64, now time.Time) (*Regulator, error) {
	if valve == nil || target < 60 || target > 110 {
		return nil, errors.New("invalid steam regulator configuration")
	}
	return &Regulator{valve: valve, target: target, last: now}, nil
}

func (r *Regulator) Adjust(reading Reading, now time.Time) (float64, error) {
	if err := Inspect(reading); err != nil {
		r.valve.Close(now)
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	elapsed := now.Sub(r.last).Seconds()
	if elapsed <= 0 {
		elapsed = 0.001
	}
	errorValue := r.target - reading.Temperature
	r.integral += errorValue * elapsed
	r.integral = math.Max(-40, math.Min(40, r.integral))
	position := 45 + errorValue*0.8 + r.integral*0.05
	position = math.Max(0, math.Min(100, position))
	r.last = now
	return position, r.valve.Set(position, now)
}

func (r *Regulator) Target() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.target
}

func (r *Regulator) SetTarget(target float64) error {
	if target < 60 || target > 110 {
		return errors.New("steam target is outside range")
	}
	r.mu.Lock()
	r.target = target
	r.integral = 0
	r.mu.Unlock()
	return nil
}
