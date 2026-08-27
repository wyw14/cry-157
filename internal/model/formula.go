package model

import (
	"errors"
	"math"
	"strings"

	"github.com/google/uuid"
)

type Ingredient struct {
	Name  string  `json:"name"`
	Bin   string  `json:"bin"`
	Ratio float64 `json:"ratio"`
}

type Formula struct {
	ID          string       `json:"id"`
	Revision    uuid.UUID    `json:"revision"`
	Name        string       `json:"name"`
	Ingredients []Ingredient `json:"ingredients"`
	TargetTemp  float64      `json:"target_temp"`
	DwellMillis int64        `json:"dwell_millis"`
	DieCode     string       `json:"die_code"`
}

func (f Formula) Validate() error {
	if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Name) == "" {
		return errors.New("formula identity is required")
	}
	if len(f.Ingredients) == 0 {
		return errors.New("formula has no ingredients")
	}
	seen := map[string]bool{}
	for _, item := range f.Ingredients {
		if item.Name == "" || item.Bin == "" || item.Ratio <= 0 {
			return errors.New("formula ingredient is invalid")
		}
		if seen[item.Bin] {
			return errors.New("formula repeats an ingredient bin")
		}
		seen[item.Bin] = true
	}
	if math.Abs(f.TotalRatio()-1) > 0.0001 {
		return errors.New("formula ratios must total one")
	}
	if f.TargetTemp < 60 || f.TargetTemp > 110 || f.DwellMillis <= 0 || f.DieCode == "" {
		return errors.New("formula process profile is invalid")
	}
	return nil
}

func (f Formula) TotalRatio() float64 {
	total := 0.0
	for _, item := range f.Ingredients {
		total += item.Ratio
	}
	return total
}

func (f Formula) Clone() Formula {
	copyValue := f
	copyValue.Ingredients = append([]Ingredient(nil), f.Ingredients...)
	return copyValue
}

func DefaultFormula() Formula {
	return Formula{
		ID: "starter-feed", Revision: uuid.New(), Name: "Starter feed",
		Ingredients: []Ingredient{{Name: "corn", Bin: "A1", Ratio: 0.62}, {Name: "soy", Bin: "B2", Ratio: 0.31}, {Name: "premix", Bin: "M1", Ratio: 0.07}},
		TargetTemp:  82, DwellMillis: 60, DieCode: "D4.0",
	}
}
