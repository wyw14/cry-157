package screen

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-157/internal/conveyor"
)

func TestScreenShutdownLetsProducersOwnEventChannel(t *testing.T) {
	sensor := NewSensor("oversize-1", 1)
	controller := NewController(sensor, conveyor.NewReturnGate())
	controller.Start(context.Background())
	controller.Shutdown()
	var publishErr error
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		publishErr = sensor.Publish(3.2, "oversize", time.Now())
	}()
	if panicked {
		t.Fatal("producer panicked after screen shutdown")
	}
	if !errors.Is(publishErr, ErrSensorStopped) {
		t.Fatalf("publish result = %v", publishErr)
	}
}
