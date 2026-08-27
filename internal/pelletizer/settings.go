package pelletizer

import (
	"errors"
	"math"
)

type Settings struct {
	DieCode       string
	FeedRateKgMin float64
	RollerGapMM   float64
	TargetAmp     float64
}

func (s Settings) Validate() error {
	if s.DieCode == "" {
		return errors.New("pelletizer die code is required")
	}
	if s.FeedRateKgMin <= 0 || s.FeedRateKgMin > 800 {
		return errors.New("pelletizer feed rate is outside range")
	}
	if s.RollerGapMM < 0.1 || s.RollerGapMM > 1.2 {
		return errors.New("pelletizer roller gap is outside range")
	}
	if s.TargetAmp <= 0 {
		return errors.New("pelletizer current target is required")
	}
	return nil
}

func (s Settings) Normalize() Settings {
	result := s
	result.FeedRateKgMin = math.Round(result.FeedRateKgMin*10) / 10
	result.RollerGapMM = math.Round(result.RollerGapMM*100) / 100
	result.TargetAmp = math.Round(result.TargetAmp*10) / 10
	return result
}

func DefaultSettings(dieCode string) Settings {
	return Settings{DieCode: dieCode, FeedRateKgMin: 260, RollerGapMM: 0.45, TargetAmp: 82}
}
