package quality

import (
	"strings"
	"testing"
)

func TestAnalyzerSamplesOwnScannedBytes(t *testing.T) {
	input := "protein=18.2,moisture=" + strings.Repeat("4", 5000) + "\n" +
		"protein=22.9,moisture=09.1\n"
	reader := NewReader(strings.NewReader(input))
	first, ok := reader.NextRaw()
	if !ok {
		t.Fatal("first analyzer record is missing")
	}
	expected := string(first)
	if _, ok = reader.NextRaw(); !ok {
		t.Fatal("second analyzer record is missing")
	}
	if observed := string(first); observed != expected {
		t.Fatalf("first record changed from %q to %q", expected, observed)
	}
}
