package conveyor

import (
	"errors"
	"sync"
	"time"
)

type JamRecovery struct {
	mu       sync.Mutex
	router   *Router
	attempts int
	last     time.Time
}

func NewJamRecovery(router *Router) *JamRecovery {
	return &JamRecovery{router: router}
}

func (j *JamRecovery) Recover(now time.Time, clear func() error) error {
	if clear == nil {
		return errors.New("jam clear operation is required")
	}
	var result error
	j.router.RouteRecovery(func() {
		result = clear()
	})
	j.mu.Lock()
	j.attempts++
	j.last = now
	j.mu.Unlock()
	return result
}

func (j *JamRecovery) Attempts() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.attempts
}

func (j *JamRecovery) LastAttempt() time.Time {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.last
}
