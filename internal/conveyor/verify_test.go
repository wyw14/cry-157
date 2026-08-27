package conveyor

import (
	"testing"
	"time"
)

func TestConcurrentJamRecoveryKeepsGlobalLockOrder(t *testing.T) {
	locks := NewLineLocks()
	forwardLocked := make(chan struct{})
	releaseForward := make(chan struct{})
	forwardDone := make(chan struct{})
	go func() {
		locks.Feed(func() {
			close(forwardLocked)
			<-releaseForward
		}, nil)
		close(forwardDone)
	}()
	<-forwardLocked
	jamLocked := make(chan struct{})
	jamDone := make(chan struct{})
	go func() {
		locks.RecoverJam(func() { close(jamLocked) }, nil)
		close(jamDone)
	}()
	select {
	case <-jamLocked:
		close(releaseForward)
		t.Fatal("jam recovery acquired the conveyor side while feed held the grinder side")
	case <-time.After(25 * time.Millisecond):
	}
	close(releaseForward)
	select {
	case <-forwardDone:
	case <-time.After(time.Second):
		t.Fatal("feed did not finish")
	}
	select {
	case <-jamDone:
	case <-time.After(time.Second):
		t.Fatal("jam recovery did not finish")
	}
}
