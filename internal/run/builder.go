package run

import (
	"errors"
	"time"

	"github.com/wyw14/cry-157/internal/formula"
	"github.com/wyw14/cry-157/internal/model"
)

type BuildResult struct {
	Run     *model.Run
	Profile formula.Profile
	MassKg  float64
}

type Builder struct {
	catalog *formula.Catalog
}

func NewBuilder(catalog *formula.Catalog) *Builder {
	return &Builder{catalog: catalog}
}

func (b *Builder) Build(formulaID string, mass float64, now time.Time) (BuildResult, error) {
	if mass <= 0 {
		return BuildResult{}, errors.New("run mass must be positive")
	}
	value, err := b.catalog.Get(formulaID)
	if err != nil {
		return BuildResult{}, err
	}
	profile, err := formula.BuildProfile(value, mass)
	if err != nil {
		return BuildResult{}, err
	}
	runValue := model.NewRun(formulaID, now)
	return BuildResult{Run: runValue, Profile: profile, MassKg: mass}, nil
}
