package conveyor

import "sync"

type MaterialLot struct {
	Bin     string
	Batch   string
	MassKg  float64
	Version uint64
}

type BinPool struct {
	mu      sync.Mutex
	cond    *sync.Cond
	lots    map[string]MaterialLot
	version uint64
}

func NewBinPool() *BinPool {
	pool := &BinPool{lots: make(map[string]MaterialLot)}
	pool.cond = sync.NewCond(&pool.mu)
	return pool
}

func (p *BinPool) Put(bin, batch string, mass float64) MaterialLot {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.version++
	lot := MaterialLot{Bin: bin, Batch: batch, MassKg: mass, Version: p.version}
	p.lots[bin] = lot
	p.cond.Broadcast()
	return lot
}

func (p *BinPool) WaitFor(bin, batch string) MaterialLot {
	p.mu.Lock()
	defer p.mu.Unlock()
	for {
		lot, ok := p.lots[bin]
		if ok && lot.Batch == batch && lot.MassKg > 0 {
			return lot
		}
		p.cond.Wait()
	}
}

func (p *BinPool) Snapshot() []MaterialLot {
	p.mu.Lock()
	defer p.mu.Unlock()
	result := make([]MaterialLot, 0, len(p.lots))
	for _, lot := range p.lots {
		result = append(result, lot)
	}
	return result
}

func (p *BinPool) Version() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.version
}
