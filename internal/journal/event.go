package journal

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        uuid.UUID       `json:"id"`
	RunID     uuid.UUID       `json:"run_id"`
	Kind      string          `json:"kind"`
	Component string          `json:"component"`
	Sequence  uint64          `json:"sequence"`
	At        time.Time       `json:"at"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Error     string          `json:"error,omitempty"`
}

func NewEvent(runID uuid.UUID, kind, component string, sequence uint64, payload any, at time.Time) (Event, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	return Event{ID: uuid.New(), RunID: runID, Kind: kind, Component: component, Sequence: sequence, At: at, Payload: encoded}, nil
}

func NewFailure(runID uuid.UUID, component string, sequence uint64, failure error, at time.Time) Event {
	text := ""
	if failure != nil {
		text = failure.Error()
	}
	return Event{ID: uuid.New(), RunID: runID, Kind: "incident", Component: component, Sequence: sequence, At: at, Error: text}
}

func (e Event) MarshalLine() ([]byte, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func DecodeEvent(data []byte) (Event, error) {
	var event Event
	err := json.Unmarshal(data, &event)
	return event, err
}
