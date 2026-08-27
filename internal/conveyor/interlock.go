package conveyor

import (
	"errors"
	"sync"
	"time"
)

type Route string

const (
	RouteStopped Route = "stopped"
	RouteProduct Route = "product"
	RouteReturn  Route = "return"
)

type Interlock struct {
	mu        sync.RWMutex
	route     Route
	sequence  uint64
	changedAt time.Time
}

func NewInterlock(now time.Time) *Interlock {
	return &Interlock{route: RouteStopped, changedAt: now}
}

func (i *Interlock) Set(route Route, now time.Time) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if route == "" {
		return errors.New("conveyor route is required")
	}
	if i.route == RouteProduct && route == RouteReturn {
		return errors.New("product route must stop before return route")
	}
	if i.route == RouteReturn && route == RouteProduct {
		return errors.New("return route must stop before product route")
	}
	i.route = route
	i.sequence++
	i.changedAt = now
	return nil
}

func (i *Interlock) Snapshot() (Route, uint64, time.Time) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.route, i.sequence, i.changedAt
}

func (i *Interlock) Stop(now time.Time) {
	i.mu.Lock()
	i.route = RouteStopped
	i.sequence++
	i.changedAt = now
	i.mu.Unlock()
}
