package cooler

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type Zone struct {
	Code       string    `json:"code"`
	InletC     float64   `json:"inlet_c"`
	OutletC    float64   `json:"outlet_c"`
	FanPercent float64   `json:"fan_percent"`
	UpdatedAt  time.Time `json:"updated_at"`
	Complete   bool      `json:"complete"`
}

type Zones struct {
	mu    sync.RWMutex
	items map[string]Zone
}

func NewZones(codes ...string) (*Zones, error) {
	values := &Zones{items: make(map[string]Zone)}
	for _, code := range codes {
		if code == "" {
			return nil, errors.New("cooler zone code is required")
		}
		values.items[code] = Zone{Code: code}
	}
	return values, nil
}

func (z *Zones) Update(code string, inlet, outlet, fan float64, now time.Time) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	zone, ok := z.items[code]
	if !ok {
		return errors.New("cooler zone not found")
	}
	if fan < 0 || fan > 100 || inlet < outlet {
		return errors.New("cooler zone reading is invalid")
	}
	zone.InletC = inlet
	zone.OutletC = outlet
	zone.FanPercent = fan
	zone.UpdatedAt = now
	zone.Complete = outlet <= 35
	z.items[code] = zone
	return nil
}

func (z *Zones) List() []Zone {
	z.mu.RLock()
	result := make([]Zone, 0, len(z.items))
	for _, zone := range z.items {
		result = append(result, zone)
	}
	z.mu.RUnlock()
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result
}

func (z *Zones) Complete() bool {
	z.mu.RLock()
	defer z.mu.RUnlock()
	if len(z.items) == 0 {
		return false
	}
	for _, zone := range z.items {
		if !zone.Complete {
			return false
		}
	}
	return true
}
