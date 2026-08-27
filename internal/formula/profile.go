package formula

import (
	"errors"
	"time"

	"github.com/wyw14/cry-157/internal/model"
)

type Profile struct {
	Formula       model.Formula
	SteamSetpoint float64
	Dwell         time.Duration
	DieCode       string
	MassByBin     map[string]float64
}

func BuildProfile(value model.Formula, batchMass float64) (Profile, error) {
	if err := value.Validate(); err != nil {
		return Profile{}, err
	}
	if batchMass <= 0 {
		return Profile{}, errors.New("batch mass must be positive")
	}
	massByBin := make(map[string]float64, len(value.Ingredients))
	for _, ingredient := range value.Ingredients {
		massByBin[ingredient.Bin] = ingredient.Ratio * batchMass
	}
	return Profile{Formula: value.Clone(), SteamSetpoint: value.TargetTemp, Dwell: time.Duration(value.DwellMillis) * time.Millisecond, DieCode: value.DieCode, MassByBin: massByBin}, nil
}

func (p Profile) RequiredBins() []string {
	result := make([]string, 0, len(p.Formula.Ingredients))
	for _, item := range p.Formula.Ingredients {
		result = append(result, item.Bin)
	}
	return result
}

func (p Profile) MassFor(bin string) float64 {
	return p.MassByBin[bin]
}

func (p Profile) TotalMass() float64 {
	total := 0.0
	for _, mass := range p.MassByBin {
		total += mass
	}
	return total
}
