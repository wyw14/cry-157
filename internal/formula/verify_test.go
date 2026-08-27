package formula

import (
	"strings"
	"testing"
)

func TestLongFormulaLineCannotBecomePartialRun(t *testing.T) {
	first := "base|Base|82|60|D4.0|corn:A1:1"
	longName := strings.Repeat("micro", 15000)
	second := "micro|Micro|83|60|D4.0|" + longName + ":M1:1"
	values, err := Parse(strings.NewReader(first + "\n" + second + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 {
		t.Fatalf("accepted %d formulas instead of 2", len(values))
	}
}
