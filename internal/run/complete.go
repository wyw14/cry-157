package run

import (
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/journal"
	"github.com/wyw14/cry-157/internal/model"
)

type Completer struct {
	advancer *Advancer
	results  *ResultStore
}

func NewCompleter(advancer *Advancer, results *ResultStore) *Completer {
	return &Completer{advancer: advancer, results: results}
}

func (c *Completer) Complete(runID uuid.UUID, proof io.Writer, details map[string]any, now time.Time) error {
	if proof == nil {
		return errors.New("run proof writer is required")
	}
	payload, err := json.Marshal(details)
	if err != nil {
		return err
	}
	if err = journal.WriteProof(proof, payload); err != nil {
		c.results.Put(Result{RunID: runID, Success: false, Message: err.Error(), FinishedAt: now, ProofBytes: 0})
		return err
	}
	if err = c.advancer.Move(runID, model.StateComplete, now); err != nil {
		return err
	}
	c.results.Put(Result{RunID: runID, Success: true, Message: "run complete", FinishedAt: now, ProofBytes: len(payload)})
	return nil
}

func (c *Completer) AllResults() []Result {
	return c.results.List()
}
