package screen

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-157/internal/conveyor"
)

// TestControllerShutdownConcurrentWithPublish reproduces the "send on closed
// channel" panic: when a batch ends (Shutdown) at the same moment the oversize
// reject sensor reports a reading (Publish), the previous implementation closed
// the events channel directly, racing with the in-flight send and panicking.
// The panic left the return gate open because gate.Close ran after the send.
//
// With the fix, Shutdown routes through Sensor.Stop, Publish observes the
// stopped state and returns ErrSensorStopped instead of sending, the process
// no longer panics, and the return gate ends up closed.
func TestControllerShutdownConcurrentWithPublish(t *testing.T) {
	gate := conveyor.NewReturnGate()
	sensor := NewSensor("oversize-1", 4)
	controller := NewController(sensor, gate)
	controller.Start(context.Background())

	const reporters = 8
	var wg sync.WaitGroup
	wg.Add(reporters + 1)
	stop := make(chan struct{})

	// Concurrent reject sensors keep reporting while shutdown runs.
	for i := 0; i < reporters; i++ {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				// Publish is expected to return ErrSensorStopped once
				// Shutdown drains the sensor, but it must never panic.
				_ = sensor.Publish(1.5, "oversize", time.Now())
			}
		}()
	}

	go func() {
		defer wg.Done()
		close(stop)
		controller.Shutdown()
	}()

	wg.Wait()

	if err := gate.EnsureClosed(); err != nil {
		t.Fatalf("return gate left open after shutdown: %v", err)
	}
}

// TestPublishAfterShutdownReturnsStopped verifies that a reject reading that
// arrives just after shutdown is reported as ErrSensorStopped rather than
// panicking on a send to a closed channel.
func TestPublishAfterShutdownReturnsStopped(t *testing.T) {
	gate := conveyor.NewReturnGate()
	sensor := NewSensor("oversize-1", 4)
	controller := NewController(sensor, gate)
	controller.Start(context.Background())
	controller.Shutdown()

	if err := sensor.Publish(2.0, "oversize", time.Now()); err != ErrSensorStopped {
		t.Fatalf("Publish after shutdown = %v, want %v", err, ErrSensorStopped)
	}
	if err := gate.EnsureClosed(); err != nil {
		t.Fatalf("return gate left open after shutdown: %v", err)
	}
}

// TestControllerRestartAfterShutdown confirms Stop's sync.Once guard does not
// block a fresh Start/Shutdown cycle (a new stop channel is wired up on Start).
func TestControllerRestartAfterShutdown(t *testing.T) {
	gate := conveyor.NewReturnGate()
	sensor := NewSensor("oversize-1", 4)
	controller := NewController(sensor, gate)

	controller.Start(context.Background())
	controller.Shutdown()
	if err := gate.EnsureClosed(); err != nil {
		t.Fatalf("return gate left open after first shutdown: %v", err)
	}

	if err := gate.Open("restart"); err != nil {
		t.Fatalf("reopen return gate: %v", err)
	}
	controller.Start(context.Background())
	controller.Shutdown()
	if err := gate.EnsureClosed(); err != nil {
		t.Fatalf("return gate left open after second shutdown: %v", err)
	}
}
