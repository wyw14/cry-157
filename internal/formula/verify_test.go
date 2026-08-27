package formula

import (
	"testing"
	"time"

	"github.com/wyw14/cry-157/internal/conveyor"
)

func TestMaterialWaiterRechecksRequiredBinAfterWake(t *testing.T) {
	gate := NewMaterialGate(conveyor.NewBinPool())
	result := make(chan conveyor.MaterialLot, 1)
	go func() {
		result <- gate.Wait("A1", "high-protein")
	}()
	time.Sleep(25 * time.Millisecond)
	gate.Supply("B2", "base-feed", 400)
	select {
	case lot := <-result:
		t.Fatalf("unrelated material released waiter: %+v", lot)
	case <-time.After(30 * time.Millisecond):
	}
	gate.Supply("A1", "high-protein", 350)
	select {
	case lot := <-result:
		if lot.Bin != "A1" || lot.Batch != "high-protein" {
			t.Fatalf("wrong lot: %+v", lot)
		}
	case <-time.After(time.Second):
		t.Fatal("matching material did not release waiter")
	}
}
