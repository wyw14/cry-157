package run

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-157/internal/die"
)

type RetryPolicy struct {
	mu       sync.Mutex
	max      int
	baseWait time.Duration
	attempts map[string]int
}

func NewRetryPolicy(max int, baseWait time.Duration) *RetryPolicy {
	return &RetryPolicy{max: max, baseWait: baseWait, attempts: make(map[string]int)}
}

func (p *RetryPolicy) Decide(key string, err error) (bool, time.Duration) {
	if !errors.Is(err, die.ErrBusy) {
		return false, 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.attempts[key] >= p.max {
		return false, 0
	}
	p.attempts[key]++
	wait := p.baseWait * time.Duration(p.attempts[key])
	return true, wait
}

func (p *RetryPolicy) Attempts(key string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.attempts[key]
}

func (p *RetryPolicy) Reset(key string) {
	p.mu.Lock()
	delete(p.attempts, key)
	p.mu.Unlock()
}
