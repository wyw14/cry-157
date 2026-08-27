package run

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/wyw14/cry-157/internal/conveyor"
	"github.com/wyw14/cry-157/internal/formula"
	"github.com/wyw14/cry-157/internal/grinder"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
)

// TestStartSurvivesRequestCancel reproduces the reported defect: a client that
// receives the run number from CreateRun and then disconnects cancels the HTTP
// request context. Before the fix the worker inherited that context, so the
// grinder stopped, the run stuck in "grinding", and no other client could
// resume it. The run's background work must be tied to the coordinator lifetime,
// not to any single request.
func TestStartSurvivesRequestCancel(t *testing.T) {
	now := time.Now()
	states := NewStateStore()
	events, err := journal.OpenStore(filepath.Join(t.TempDir(), "events.jsonl"))
	if err != nil {
		t.Fatalf("journal open failed: %v", err)
	}
	advancer := NewAdvancer(states, events)
	feeder := grinder.NewFeeder(conveyor.NewLineLocks())
	control := grinder.NewController(now)
	catalog, err := formula.NewCatalog(model.DefaultFormula())
	if err != nil {
		t.Fatalf("catalog build failed: %v", err)
	}
	coordinator := NewCoordinator(NewBuilder(catalog), states, advancer, feeder, control, events, context.Background())

	// The creating request's context is cancelled as soon as the run number is
	// returned to the client, simulating an immediate disconnect.
	requestCtx, requestCancel := context.WithCancel(context.Background())
	runValue, err := coordinator.Start(requestCtx, "starter-feed", 800, now)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	requestCancel()

	// Give the worker's ticker a moment; if it had inherited the request
	// context it would have stopped the controller here.
	time.Sleep(20 * time.Millisecond)

	status, _, _ := control.Snapshot()
	if status.State != model.EquipmentRunning {
		t.Fatalf("grinder stopped after client disconnect: state=%s", status.State)
	}
	if heartbeats := coordinator.WorkerHeartbeats(runValue.ID); heartbeats == 0 {
		t.Fatal("grinder worker is not heartbeating after client disconnect")
	}

	// Another client must be able to read the run and drive it forward.
	fetched, err := coordinator.Run(runValue.ID)
	if err != nil {
		t.Fatalf("Run lookup failed: %v", err)
	}
	if fetched.State != model.StateGrinding {
		t.Fatalf("run left grinding after client disconnect: state=%s", fetched.State)
	}
	execution, err := coordinator.Execution(runValue.ID)
	if err != nil {
		t.Fatalf("Execution lookup failed for resuming client: %v", err)
	}
	if execution.Worker == nil || execution.Cancel == nil {
		t.Fatal("execution is missing its worker or cancel")
	}

	// The run only ends when Stop is called explicitly, not when a request ends.
	if err = coordinator.Stop(runValue.ID); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	status, _, _ = control.Snapshot()
	if status.State != model.EquipmentReady {
		t.Fatalf("grinder not stopped after Stop: state=%s", status.State)
	}
}
