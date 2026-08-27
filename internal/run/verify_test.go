package run_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-157/internal/service"
)

func TestRunLifetimeIsIndependentFromCreateRequest(t *testing.T) {
	runtime, err := service.Bootstrap(t.TempDir(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	requestContext, cancel := context.WithCancel(context.Background())
	value, err := runtime.CreateRun(requestContext, "starter-feed", 600, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	time.Sleep(20 * time.Millisecond)
	before := runtime.WorkerHeartbeats(value.ID)
	time.Sleep(25 * time.Millisecond)
	after := runtime.WorkerHeartbeats(value.ID)
	if after <= before {
		t.Fatalf("worker stopped with request context: before=%d after=%d", before, after)
	}
	current, err := runtime.Run(value.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != "grinding" {
		t.Fatalf("run state = %s", current.State)
	}
}
