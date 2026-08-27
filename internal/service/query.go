package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
	"github.com/wyw14/cry-157/internal/run"
)

type Health struct {
	Status      string    `json:"status"`
	StartedAt   time.Time `json:"started_at"`
	Runs        int       `json:"runs"`
	Active      int       `json:"active"`
	Events      int       `json:"events"`
	Completed   int       `json:"completed"`
	Heartbeats  uint64    `json:"heartbeats"`
	Emergency   int       `json:"emergency_stops"`
	MaterialRev uint64    `json:"material_revision"`
	Description string    `json:"description"`
}

func (r *Runtime) Health() Health {
	runs := r.coordinator.Runs()
	heartbeats := uint64(0)
	for _, value := range runs {
		heartbeats += r.WorkerHeartbeats(value.ID)
	}
	return Health{Status: "ok", StartedAt: r.createdAt, Runs: len(runs), Active: r.coordinator.ActiveRuns(), Events: r.events.Count(), Completed: len(r.Results()), Heartbeats: heartbeats, Emergency: r.emergency.Count(), MaterialRev: r.materialPool.Version(), Description: r.String()}
}

func (r *Runtime) Runs() []model.Run {
	return r.coordinator.Runs()
}

func (r *Runtime) Run(runID uuid.UUID) (model.Run, error) {
	return r.coordinator.Run(runID)
}

func (r *Runtime) Results() []run.Result {
	return r.completer.AllResults()
}

func (r *Runtime) Formulas() []model.Formula {
	return r.catalog.List()
}

func (r *Runtime) Equipment() []model.EquipmentStatus {
	values := make(map[string]model.EquipmentStatus)
	grinderStatus, _, _ := r.grinderControl.Snapshot()
	values[grinderStatus.Code] = grinderStatus
	pelletStatus, _, _ := r.pelletControl.Snapshot()
	values[pelletStatus.Code] = pelletStatus
	_, _, interlockAt := r.lineRouter.Interlock().Snapshot()
	values["conveyor"] = model.EquipmentStatus{Code: "conveyor", State: model.EquipmentReady, UpdatedAt: interlockAt}
	_, _, gateSequence := r.returnGate.Snapshot()
	values["return-gate"] = model.EquipmentStatus{Code: "return-gate", State: model.EquipmentReady, Sequence: gateSequence, UpdatedAt: time.Now()}
	for _, zone := range r.zones.List() {
		state := model.EquipmentRunning
		if zone.Complete {
			state = model.EquipmentReady
		}
		values["cooler-"+zone.Code] = model.EquipmentStatus{Code: "cooler-" + zone.Code, State: state, UpdatedAt: zone.UpdatedAt}
	}
	return model.SortedEquipment(values)
}

func (r *Runtime) Quality(runID uuid.UUID) ([]model.QualitySample, error) {
	if runID == uuid.Nil {
		return nil, errors.New("run identity is required")
	}
	r.mu.RLock()
	release := r.releases[runID.String()]
	r.mu.RUnlock()
	if release != nil {
		_, _ = release.value.Snapshot()
	}
	_ = r.samples.Accepted(runID)
	return r.samples.ForRun(runID), nil
}

func (r *Runtime) Incidents() []journal.Event {
	return r.events.Incidents()
}

func (r *Runtime) Events(runID uuid.UUID) []journal.Event {
	return r.coordinator.Events(runID)
}

func (r *Runtime) WorkerHeartbeats(runID uuid.UUID) uint64 {
	return r.coordinator.WorkerHeartbeats(runID)
}
