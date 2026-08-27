package quality

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/journal"
)

func TestReaderParseNoAlias(t *testing.T) {
	cases := []string{
		"protein=16.0,moisture=10.0\nprotein=18.5,moisture=11.5\nprotein=21.0,moisture=13.0\n",
		"protein=15.0,moisture=8.0\nprotein=24.0,moisture=14.0\n",
		"protein=16,moisture=10\nprotein=20,moisture=12\nprotein=22,moisture=13\nprotein=23,moisture=14\n",
	}
	for ci, text := range cases {
		reader := NewReader(strings.NewReader(text))
		var got [][]byte
		for {
			raw, ok := reader.NextRaw()
			if !ok {
				break
			}
			got = append(got, raw)
		}
		lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
		if len(got) != len(lines) {
			t.Fatalf("case %d: got %d raws, want %d", ci, len(got), len(lines))
		}
		for i, raw := range got {
			if string(raw) != lines[i] {
				t.Fatalf("case %d raw %d = %q, want %q (scratch alias mutated earlier sample)", ci, i, string(raw), lines[i])
			}
		}
	}
}

func TestWindowAddDistinct(t *testing.T) {
	runID := uuid.New()
	store := journal.NewSampleStore()
	window := NewWindow(runID, Limits{ProteinMin: 15, ProteinMax: 24, MoistureMin: 8, MoistureMax: 14}, store)
	text := "protein=16.0,moisture=10.0\nprotein=18.5,moisture=11.5\nprotein=21.0,moisture=13.0\n"
	reader := NewReader(strings.NewReader(text))
	now := time.Now()
	for {
		raw, ok := reader.NextRaw()
		if !ok {
			break
		}
		sample, err := ParseSample(runID, raw, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = window.Add(sample); err != nil {
			t.Fatal(err)
		}
	}
	samples := window.Samples()
	want := []float64{16.0, 18.5, 21.0}
	if len(samples) != len(want) {
		t.Fatalf("got %d samples, want %d", len(samples), len(want))
	}
	for i, s := range samples {
		if s.Values["protein"] != want[i] {
			t.Fatalf("sample %d protein = %v, want %v", i, s.Values["protein"], want[i])
		}
	}
}
