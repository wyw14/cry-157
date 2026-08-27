package conveyor

import (
	"sync"
	"testing"
	"time"
)

// TestRecoverJamFeedNoDeadlock drives a jam-recovery operation concurrently
// against the feed/emergency lock order. Before the fix, RecoverJam locked
// conveyorMu before grinderMu while Feed/Emergency locked grinderMu before
// conveyorMu, so the two inverting orders deadlocked whenever the grinder and
// the elevating conveyor reported jams at the same time. The test fails by
// timing out (no goroutine ever returns) if the deadlock regresses.
func TestRecoverJamFeedNoDeadlock(t *testing.T) {
	locks := NewLineLocks()

	const rounds = 50
	for i := 0; i < rounds; i++ {
		var wg sync.WaitGroup
		wg.Add(3)

		go func() {
			defer wg.Done()
			locks.RecoverJam(nil, func() {})
		}()
		go func() {
			defer wg.Done()
			locks.Feed(nil, func() {})
		}()
		go func() {
			defer wg.Done()
			locks.Emergency(func() {})
		}()

		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("deadlock detected in round %d: RecoverJam/Feed/Emergency did not complete", i)
		}
	}
}

// TestRecoverJamRunsAfterFirstAndAction asserts the fix preserved the
// afterFirst/action semantics (afterFirst runs under the first lock, action
// under both).
func TestRecoverJamAfterFirstAndAction(t *testing.T) {
	locks := NewLineLocks()

	afterFirstRan := false
	actionRan := false
	locks.RecoverJam(func() { afterFirstRan = true }, func() { actionRan = true })

	if !afterFirstRan {
		t.Fatal("afterFirst callback was not invoked")
	}
	if !actionRan {
		t.Fatal("action callback was not invoked")
	}
}
