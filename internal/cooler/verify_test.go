package cooler

import (
	"context"
	"testing"
	"time"
)

func TestCoolerRegistersZonesBeforeWaiting(t *testing.T) {
	zones, err := NewZones("north", "south")
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	coordinator := NewCoordinator(NewZoneWorker(zones, time.Millisecond), start)
	done := make(chan error, 1)
	go func() {
		done <- coordinator.Process(context.Background(), []string{"north", "south"}, 82)
	}()
	select {
	case err = <-done:
		t.Fatalf("cooler returned before workers started: %v", err)
	case <-time.After(25 * time.Millisecond):
	}
	close(start)
	select {
	case err = <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cooler workers did not finish")
	}
	if !zones.Complete() {
		t.Fatal("cooler reported completion without complete zones")
	}
}
