package run

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/formula"
	"github.com/wyw14/cry-157/internal/grinder"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
)

type Execution struct {
	Profile formula.Profile
	MassKg  float64
	Cancel  context.CancelFunc
	Worker  *grinder.Worker
}

type Coordinator struct {
	mu        sync.RWMutex
	builder   *Builder
	states    *StateStore
	advancer  *Advancer
	feeder    *grinder.Feeder
	control   *grinder.Controller
	journal   *journal.Store
	execution map[uuid.UUID]*Execution
}

func NewCoordinator(builder *Builder, states *StateStore, advancer *Advancer, feeder *grinder.Feeder, control *grinder.Controller, events *journal.Store) *Coordinator {
	return &Coordinator{builder: builder, states: states, advancer: advancer, feeder: feeder, control: control, journal: events, execution: make(map[uuid.UUID]*Execution)}
}

func (c *Coordinator) Start(requestContext context.Context, formulaID string, mass float64, now time.Time) (model.Run, error) {
	built, err := c.builder.Build(formulaID, mass, now)
	if err != nil {
		return model.Run{}, err
	}
	if err = c.states.Add(built.Run); err != nil {
		return model.Run{}, err
	}
	runContext, cancel := context.WithCancel(context.Background())
	worker := grinder.NewWorker(c.control)
	if err = worker.Start(runContext, 5*time.Millisecond); err != nil {
		cancel()
		built.Run.Fail(err, now)
		return built.Run.Snapshot(), err
	}
	if err = c.feeder.Feed(built.MassKg, nil); err != nil {
		worker.Stop()
		cancel()
		built.Run.Fail(err, now)
		return built.Run.Snapshot(), err
	}
	if err = c.advancer.Move(built.Run.ID, model.StateGrinding, now); err != nil {
		worker.Stop()
		cancel()
		return built.Run.Snapshot(), err
	}
	c.mu.Lock()
	c.execution[built.Run.ID] = &Execution{Profile: built.Profile, MassKg: built.MassKg, Cancel: cancel, Worker: worker}
	c.mu.Unlock()
	_ = requestContext
	return built.Run.Snapshot(), nil
}

func (c *Coordinator) Execution(runID uuid.UUID) (*Execution, error) {
	c.mu.RLock()
	value, ok := c.execution[runID]
	c.mu.RUnlock()
	if !ok {
		return nil, errors.New("run execution not found")
	}
	return value, nil
}

func (c *Coordinator) Stop(runID uuid.UUID) error {
	c.mu.Lock()
	value, ok := c.execution[runID]
	delete(c.execution, runID)
	c.mu.Unlock()
	if !ok {
		return errors.New("run execution not found")
	}
	value.Worker.Stop()
	value.Cancel()
	c.control.Stop(time.Now())
	return nil
}

func (c *Coordinator) Run(runID uuid.UUID) (model.Run, error) {
	value, err := c.states.Get(runID)
	if err != nil {
		return model.Run{}, err
	}
	return value.Snapshot(), nil
}

func (c *Coordinator) Runs() []model.Run {
	return c.states.List()
}

func (c *Coordinator) WorkerHeartbeats(runID uuid.UUID) uint64 {
	execution, err := c.Execution(runID)
	if err != nil {
		return 0
	}
	return execution.Worker.Heartbeats()
}

func (c *Coordinator) Events(runID uuid.UUID) []journal.Event {
	return c.journal.EventsForRun(runID)
}

func (c *Coordinator) ActiveRuns() int {
	return c.states.ActiveCount()
}
