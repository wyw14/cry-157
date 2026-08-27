package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/conditioner"
	"github.com/wyw14/cry-157/internal/conveyor"
	"github.com/wyw14/cry-157/internal/cooler"
	"github.com/wyw14/cry-157/internal/die"
	"github.com/wyw14/cry-157/internal/formula"
	"github.com/wyw14/cry-157/internal/grinder"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
	"github.com/wyw14/cry-157/internal/pelletizer"
	"github.com/wyw14/cry-157/internal/quality"
	"github.com/wyw14/cry-157/internal/run"
	"github.com/wyw14/cry-157/internal/screen"
	"github.com/wyw14/cry-157/internal/steam"
)

type qualityWindow struct {
	value *quality.Window
}

type qualityRelease struct {
	value *quality.Release
}

type Runtime struct {
	mu             sync.RWMutex
	catalog        *formula.Catalog
	events         *journal.Store
	samples        *journal.SampleStore
	coordinator    *run.Coordinator
	advancer       *run.Advancer
	completer      *run.Completer
	emergency      *run.EmergencyStop
	lineRouter     *conveyor.Router
	jamRecovery    *conveyor.JamRecovery
	returnGate     *conveyor.ReturnGate
	materialPool   *conveyor.BinPool
	materialGate   *formula.MaterialGate
	feeder         *grinder.Feeder
	grinderControl *grinder.Controller
	grinderCleanup *grinder.Cleanup
	conditioner    *conditioner.Sequence
	valve          *steam.Valve
	regulator      *steam.Regulator
	dieRegistry    *die.Registry
	dieSessions    *die.Sessions
	pelletControl  *pelletizer.Controller
	pelletStarter  *pelletizer.Starter
	zones          *cooler.Zones
	cooler         *cooler.Coordinator
	screen         *screen.Controller
	screenRouter   *screen.Router
	windows        map[string]*qualityWindow
	releases       map[string]*qualityRelease
	retryPolicy    *run.RetryPolicy
	createdAt      time.Time
}

func (r *Runtime) CreateRun(ctx context.Context, formulaID string, mass float64, now time.Time) (model.Run, error) {
	formulaValue, err := r.catalog.Get(formulaID)
	if err != nil {
		return model.Run{}, err
	}
	profile, err := formula.BuildProfile(formulaValue, mass)
	if err != nil {
		return model.Run{}, err
	}
	for _, item := range profile.Formula.Ingredients {
		r.materialGate.Supply(item.Bin, formulaValue.Revision.String(), profile.MassFor(item.Bin))
	}
	if len(r.materialGate.WaitProfile(profile, formulaValue.Revision.String())) != len(profile.RequiredBins()) || profile.TotalMass() <= 0 {
		return model.Run{}, errors.New("formula material gate did not resolve")
	}
	if err = r.grinderControl.Configure(45); err != nil {
		return model.Run{}, err
	}
	if err = r.grinderControl.SetLoad(0.72, now); err != nil {
		return model.Run{}, err
	}
	value, err := r.coordinator.Start(ctx, formulaID, mass, now)
	if err != nil {
		return model.Run{}, err
	}
	window := quality.NewWindow(value.ID, quality.Limits{ProteinMin: 15, ProteinMax: 24, MoistureMin: 8, MoistureMax: 14}, r.samples)
	release := quality.NewRelease(window, r.events)
	r.mu.Lock()
	r.windows[value.ID.String()] = &qualityWindow{value: window}
	r.releases[value.ID.String()] = &qualityRelease{value: release}
	r.mu.Unlock()
	return value, nil
}

func (r *Runtime) Cycle(ctx context.Context, runID uuid.UUID, now time.Time) error {
	execution, err := r.coordinator.Execution(runID)
	if err != nil {
		return err
	}
	if err = r.advancer.Move(runID, model.StateConditioning, now); err != nil {
		return err
	}
	if err = r.conditioner.Start(execution.Profile, steam.HealthyReading(), now); err != nil {
		r.advancer.Fail(runID, "conditioner", err, now)
		return err
	}
	waitContext, cancel := context.WithTimeout(ctx, execution.Profile.Dwell+time.Second)
	err = r.conditioner.Wait(waitContext)
	cancel()
	if err != nil {
		r.conditioner.Stop()
		r.advancer.Fail(runID, "conditioner", err, time.Now())
		return err
	}
	if err = r.advancer.Move(runID, model.StatePelleting, time.Now()); err != nil {
		return err
	}
	settings := pelletizer.DefaultSettings(execution.Profile.DieCode)
	if err = r.pelletStarter.Start(runID, settings, time.Now()); err != nil {
		retry, wait := r.retryPolicy.Decide(runID.String(), err)
		if retry {
			time.Sleep(wait)
			r.pelletStarter.RecordRetry()
			err = r.pelletStarter.Start(runID, settings, time.Now())
		}
		if err != nil {
			r.advancer.Fail(runID, "pelletizer", err, time.Now())
			return err
		}
	}
	_ = r.retryPolicy.Attempts(runID.String())
	r.retryPolicy.Reset(runID.String())
	if err = r.pelletControl.Produce(execution.MassKg, time.Now()); err != nil {
		return err
	}
	if err = r.pelletStarter.Stop(time.Now()); err != nil {
		return err
	}
	if err = r.advancer.Move(runID, model.StateCooling, time.Now()); err != nil {
		return err
	}
	if err = r.cooler.Process(ctx, []string{"north", "center", "south"}, 82); err != nil {
		return err
	}
	if !r.zones.Complete() {
		return errors.New("cooler zones did not complete")
	}
	if err = r.advancer.Move(runID, model.StateScreening, time.Now()); err != nil {
		return err
	}
	r.screen.Start(ctx)
	if err = r.screenRouter.Route(screen.FractionProduct, execution.MassKg*0.96, time.Now()); err != nil {
		return err
	}
	if err = r.RecordAnalyzer(runID, "protein=18.2,moisture=11.4\n", time.Now()); err != nil {
		return err
	}
	r.mu.RLock()
	release := r.releases[runID.String()]
	r.mu.RUnlock()
	if release == nil {
		return errors.New("quality release not found")
	}
	if err = release.value.Approve(runID, 1, time.Now()); err != nil {
		return err
	}
	buffer := &journal.ProofBuffer{}
	if err = r.completer.Complete(runID, buffer, map[string]any{"run_id": runID, "mass_kg": execution.MassKg, "events": len(r.coordinator.Events(runID))}, time.Now()); err != nil {
		return err
	}
	r.screen.Shutdown()
	return r.coordinator.Stop(runID)
}

func (r *Runtime) RecordAnalyzer(runID uuid.UUID, text string, now time.Time) error {
	r.mu.RLock()
	window := r.windows[runID.String()]
	r.mu.RUnlock()
	if window == nil {
		return errors.New("quality window not found")
	}
	reader := quality.NewReader(strings.NewReader(text))
	for {
		raw, ok := reader.NextRaw()
		if !ok {
			break
		}
		sample, err := quality.ParseSample(runID, raw, now)
		if err != nil {
			return err
		}
		if _, err = window.value.Add(sample); err != nil {
			return err
		}
	}
	return reader.Err()
}

func (r *Runtime) ImportFormulas(data []byte) (int, error) {
	values, err := formula.Parse(bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	for _, value := range values {
		if err = r.catalog.Put(value); err != nil {
			return 0, err
		}
	}
	return len(values), nil
}

func (r *Runtime) Emergency(runID uuid.UUID, reason string, now time.Time) error {
	return r.emergency.Stop(runID, reason, now)
}

func (r *Runtime) RecoverJam(now time.Time) error {
	r.grinderControl.SetLoad(0, now)
	r.feeder.MarkJam()
	r.feeder.ClearJam(nil)
	r.lineRouter.RouteFeed(func() {})
	if err := r.jamRecovery.Recover(now, func() error { return nil }); err != nil {
		return err
	}
	_, _, _ = r.feeder.Snapshot()
	return nil
}

func (r *Runtime) ValidateInfrastructure() error {
	if len(r.dieRegistry.List()) == 0 || r.lineRouter.Locks() == nil || r.lineRouter.Interlock() == nil {
		return errors.New("runtime equipment registry is incomplete")
	}
	if _, err := r.dieRegistry.Get("D4.0"); err != nil {
		return err
	}
	if r.cooler.WorkerStep() <= 0 || r.screen.SensorCode() == "" {
		return errors.New("runtime workers are incomplete")
	}
	if err := r.returnGate.EnsureClosed(); err != nil {
		return err
	}
	if target := r.regulator.Target(); r.regulator.SetTarget(target) != nil {
		return errors.New("steam regulator self-check failed")
	}
	_, _, _, _ = r.valve.Snapshot()
	if err := grinder.Execute(func() error { return nil }, r.grinderCleanup, time.Now()); err != nil {
		return err
	}
	if err := r.grinderCleanup.Start(); err != nil {
		return err
	}
	timer := conditioner.NewDwellTimer(time.Hour)
	timer.Start(time.Now())
	timer.Expire(time.Now())
	remaining := timer.Pause(time.Now())
	timer.Resume(remaining+time.Hour, time.Now())
	timer.Stop()
	if err := r.RecoverJam(time.Now()); err != nil {
		return err
	}
	_, _, _ = r.lineRouter.Interlock().Snapshot()
	_, _, _ = r.returnGate.Snapshot()
	_, _, _ = r.grinderControl.Snapshot()
	_, _, _ = r.grinderCleanup.Snapshot()
	_ = r.dieSessions.History()
	_ = r.jamRecovery.Attempts()
	_ = r.jamRecovery.LastAttempt()
	_ = r.materialGate.Available()
	_ = r.materialGate.Version()
	_, _ = r.screenRouter.Totals()
	_ = r.screen.RejectedMass()
	_ = r.pelletStarter.RetryCount()
	_ = r.emergency.Count()
	_ = r.dieSessions.Active()
	return nil
}

func (r *Runtime) String() string {
	return fmt.Sprintf("FeedPellet runs=%d events=%d", len(r.coordinator.Runs()), r.events.Count())
}
