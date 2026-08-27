package service

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/wyw14/cry-157/internal/conditioner"
	"github.com/wyw14/cry-157/internal/conveyor"
	"github.com/wyw14/cry-157/internal/cooler"
	"github.com/wyw14/cry-157/internal/die"
	"github.com/wyw14/cry-157/internal/formula"
	"github.com/wyw14/cry-157/internal/grinder"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
	"github.com/wyw14/cry-157/internal/pelletizer"
	"github.com/wyw14/cry-157/internal/run"
	"github.com/wyw14/cry-157/internal/screen"
	"github.com/wyw14/cry-157/internal/steam"
)

func Bootstrap(dataDir string, now time.Time) (*Runtime, error) {
	return BootstrapWithContext(dataDir, now, context.Background())
}

// BootstrapWithContext is like Bootstrap but lets the caller supply the
// coordinator's lifetime context. The lifetime is the only context that may
// cancel an in-flight run; request contexts never reach it, so a client
// disconnect after CreateRun can no longer halt the production line.
func BootstrapWithContext(dataDir string, now time.Time, lifetime context.Context) (*Runtime, error) {
	if dataDir == "" {
		return nil, errors.New("data directory is required")
	}
	events, err := journal.OpenStore(filepath.Join(dataDir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	catalog, err := formula.NewCatalog(model.DefaultFormula())
	if err != nil {
		return nil, err
	}
	lineLocks := conveyor.NewLineLocks()
	interlock := conveyor.NewInterlock(now)
	router := conveyor.NewRouter(lineLocks, interlock)
	materialPool := conveyor.NewBinPool()
	materialGate := formula.NewMaterialGate(materialPool)
	feeder := grinder.NewFeeder(lineLocks)
	grinderControl := grinder.NewController(now)
	states := run.NewStateStore()
	advancer := run.NewAdvancer(states, events)
	coordinator := run.NewCoordinator(run.NewBuilder(catalog), states, advancer, feeder, grinderControl, events, lifetime)
	valve := steam.NewValve(now)
	regulator, err := steam.NewRegulator(valve, 82, now)
	if err != nil {
		return nil, err
	}
	conditionStart := conditioner.NewStarter(regulator)
	sequence := conditioner.NewSequence(conditionStart)
	dieRegistry, err := die.NewRegistry(die.Spec{Code: "D4.0", HoleMM: 4, OpenArea: 0.36, Installed: true, Inspected: now})
	if err != nil {
		return nil, err
	}
	dieSessions := die.NewSessions()
	pelletControl := pelletizer.NewController(now)
	pelletStart := pelletizer.NewStarter(dieSessions, pelletControl)
	zones, err := cooler.NewZones("north", "center", "south")
	if err != nil {
		return nil, err
	}
	zoneWorker := cooler.NewZoneWorker(zones, time.Millisecond)
	ready := make(chan struct{})
	close(ready)
	coolerControl := cooler.NewCoordinator(zoneWorker, ready)
	returnGate := conveyor.NewReturnGate()
	sensor := screen.NewSensor("oversize-1", 16)
	screenControl := screen.NewController(sensor, returnGate)
	screenRouter := screen.NewRouter(interlock, sensor)
	results := run.NewResultStore()
	runtime := &Runtime{
		catalog: catalog, events: events, samples: journal.NewSampleStore(), coordinator: coordinator,
		advancer: advancer, completer: run.NewCompleter(advancer, results), emergency: run.NewEmergencyStop(advancer, lineLocks),
		lineRouter: router, jamRecovery: conveyor.NewJamRecovery(router), returnGate: returnGate, materialPool: materialPool, materialGate: materialGate,
		feeder: feeder, grinderControl: grinderControl, grinderCleanup: grinder.NewCleanup(), conditioner: sequence,
		valve: valve, regulator: regulator, dieRegistry: dieRegistry, dieSessions: dieSessions, pelletControl: pelletControl, pelletStarter: pelletStart,
		zones: zones, cooler: coolerControl, screen: screenControl, screenRouter: screenRouter,
		windows: make(map[string]*qualityWindow), releases: make(map[string]*qualityRelease), retryPolicy: run.NewRetryPolicy(2, time.Millisecond), createdAt: now,
	}
	return runtime, nil
}
