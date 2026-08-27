package formula

import "github.com/wyw14/cry-157/internal/conveyor"

type MaterialGate struct {
	pool *conveyor.BinPool
}

func NewMaterialGate(pool *conveyor.BinPool) *MaterialGate {
	return &MaterialGate{pool: pool}
}

func (g *MaterialGate) Wait(bin, batch string) conveyor.MaterialLot {
	return g.pool.WaitFor(bin, batch)
}

func (g *MaterialGate) Supply(bin, batch string, mass float64) conveyor.MaterialLot {
	return g.pool.Put(bin, batch, mass)
}

func (g *MaterialGate) WaitProfile(profile Profile, batch string) []conveyor.MaterialLot {
	result := make([]conveyor.MaterialLot, 0, len(profile.Formula.Ingredients))
	for _, item := range profile.Formula.Ingredients {
		result = append(result, g.Wait(item.Bin, batch))
	}
	return result
}

func (g *MaterialGate) Available() []conveyor.MaterialLot {
	return g.pool.Snapshot()
}

func (g *MaterialGate) Version() uint64 {
	return g.pool.Version()
}
