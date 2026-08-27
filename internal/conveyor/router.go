package conveyor

import "sync"

type LineLocks struct {
	grinderMu  sync.Mutex
	conveyorMu sync.Mutex
}

func NewLineLocks() *LineLocks {
	return &LineLocks{}
}

func (l *LineLocks) withLocks(afterFirst func(), action func()) {
	l.grinderMu.Lock()
	defer l.grinderMu.Unlock()
	if afterFirst != nil {
		afterFirst()
	}
	l.conveyorMu.Lock()
	defer l.conveyorMu.Unlock()
	if action != nil {
		action()
	}
}

func (l *LineLocks) Feed(afterFirst func(), action func()) {
	l.withLocks(afterFirst, action)
}

// RecoverJam mirrors the grinder→conveyor lock order used by Feed and
// Emergency. Acquiring conveyorMu before grinderMu here would invert that
// order and deadlock against any concurrent Feed/Emergency operation — which
// is exactly what happens when the grinder and the elevating conveyor report
// jams at the same time and recovery runs against an emergency stop.
func (l *LineLocks) RecoverJam(afterFirst func(), action func()) {
	l.grinderMu.Lock()
	defer l.grinderMu.Unlock()
	if afterFirst != nil {
		afterFirst()
	}
	l.conveyorMu.Lock()
	defer l.conveyorMu.Unlock()
	if action != nil {
		action()
	}
}

func (l *LineLocks) Emergency(action func()) {
	l.withLocks(nil, action)
}

type Router struct {
	locks     *LineLocks
	interlock *Interlock
}

func NewRouter(locks *LineLocks, interlock *Interlock) *Router {
	return &Router{locks: locks, interlock: interlock}
}

func (r *Router) RouteFeed(action func()) {
	r.locks.Feed(nil, action)
}

func (r *Router) RouteRecovery(action func()) {
	r.locks.RecoverJam(nil, action)
}

func (r *Router) Locks() *LineLocks {
	return r.locks
}

func (r *Router) Interlock() *Interlock {
	return r.interlock
}
