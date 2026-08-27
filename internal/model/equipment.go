package model

import (
	"sort"
	"time"

	"github.com/google/uuid"
)

type EquipmentState string

const (
	EquipmentReady   EquipmentState = "ready"
	EquipmentRunning EquipmentState = "running"
	EquipmentFaulted EquipmentState = "faulted"
)

type EquipmentStatus struct {
	Code      string         `json:"code"`
	State     EquipmentState `json:"state"`
	Sequence  uint64         `json:"sequence"`
	UpdatedAt time.Time      `json:"updated_at"`
	Detail    string         `json:"detail,omitempty"`
}

type QualitySample struct {
	ID       uuid.UUID          `json:"id"`
	RunID    uuid.UUID          `json:"run_id"`
	Observed time.Time          `json:"observed"`
	Values   map[string]float64 `json:"values"`
	Raw      []byte             `json:"raw,omitempty"`
	Accepted bool               `json:"accepted"`
	Reason   string             `json:"reason,omitempty"`
}

func (s QualitySample) Clone() QualitySample {
	copyValue := s
	copyValue.Raw = append([]byte(nil), s.Raw...)
	copyValue.Values = make(map[string]float64, len(s.Values))
	for key, value := range s.Values {
		copyValue.Values[key] = value
	}
	return copyValue
}

func SortedEquipment(values map[string]EquipmentStatus) []EquipmentStatus {
	result := make([]EquipmentStatus, 0, len(values))
	for _, status := range values {
		result = append(result, status)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result
}
