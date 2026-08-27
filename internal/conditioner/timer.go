package conditioner

import (
	"sync"
	"time"
)

type DwellTimer struct {
	mu         sync.Mutex
	signal     chan time.Time
	timer      *time.Timer
	generation uint64
	remaining  time.Duration
	deadline   time.Time
}

func NewDwellTimer(duration time.Duration) *DwellTimer {
	return &DwellTimer{signal: make(chan time.Time, 1), remaining: duration}
}

func (d *DwellTimer) Start(now time.Time) {
	d.mu.Lock()
	d.generation++
	generation := d.generation
	d.deadline = now.Add(d.remaining)
	d.timer = time.AfterFunc(d.remaining, func() { d.deliver(generation, time.Now()) })
	d.mu.Unlock()
}

func (d *DwellTimer) deliver(generation uint64, at time.Time) {
	d.mu.Lock()
	valid := generation == d.generation
	d.mu.Unlock()
	if valid {
		select {
		case d.signal <- at:
		default:
		}
	}
}

func (d *DwellTimer) Expire(at time.Time) {
	d.mu.Lock()
	generation := d.generation
	d.mu.Unlock()
	d.deliver(generation, at)
}

func (d *DwellTimer) Pause(now time.Time) time.Duration {
	d.mu.Lock()
	if d.timer != nil {
		d.timer.Stop()
	}
	remaining := d.deadline.Sub(now)
	if remaining < 0 {
		remaining = 0
	}
	d.remaining = remaining
	d.generation++
	d.mu.Unlock()
	select {
	case <-d.signal:
	default:
	}
	return remaining
}

func (d *DwellTimer) Resume(duration time.Duration, now time.Time) {
	d.mu.Lock()
	d.remaining = duration
	d.mu.Unlock()
	d.Start(now)
}

func (d *DwellTimer) C() <-chan time.Time {
	return d.signal
}

func (d *DwellTimer) Stop() {
	d.mu.Lock()
	d.generation++
	if d.timer != nil {
		d.timer.Stop()
	}
	d.mu.Unlock()
}
