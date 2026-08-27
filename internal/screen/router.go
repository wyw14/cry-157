package screen

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-157/internal/conveyor"
)

type Fraction string

const (
	FractionProduct Fraction = "product"
	FractionReject  Fraction = "reject"
)

type Router struct {
	mu        sync.RWMutex
	interlock *conveyor.Interlock
	sensor    *Sensor
	productKg float64
	rejectKg  float64
}

func NewRouter(interlock *conveyor.Interlock, sensor *Sensor) *Router {
	return &Router{interlock: interlock, sensor: sensor}
}

func (r *Router) Route(fraction Fraction, mass float64, now time.Time) error {
	if mass <= 0 {
		return errors.New("screen fraction mass must be positive")
	}
	switch fraction {
	case FractionProduct:
		if err := r.interlock.Set(conveyor.RouteProduct, now); err != nil {
			return err
		}
		r.mu.Lock()
		r.productKg += mass
		r.mu.Unlock()
		return nil
	case FractionReject:
		r.interlock.Stop(now)
		if err := r.interlock.Set(conveyor.RouteReturn, now); err != nil {
			return err
		}
		if err := r.sensor.Publish(mass, "oversize", now); err != nil {
			return err
		}
		r.mu.Lock()
		r.rejectKg += mass
		r.mu.Unlock()
		return nil
	default:
		return errors.New("unknown screen fraction")
	}
}

func (r *Router) Totals() (float64, float64) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.productKg, r.rejectKg
}
