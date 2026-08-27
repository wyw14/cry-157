package service

import (
	"testing"
	"time"
)

func TestRecordAnalyzerMultiSampleRepro(t *testing.T) {
	runtime, err := Bootstrap(t.TempDir(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	runValue, err := runtime.CreateRun(t.Context(), "starter-feed", 800, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// Upload three distinct protein/moisture records in one batch.
	text := "protein=16.0,moisture=10.0\nprotein=18.5,moisture=11.5\nprotein=21.0,moisture=13.0\n"
	if err = runtime.RecordAnalyzer(runValue.ID, text, time.Now()); err != nil {
		t.Fatal(err)
	}
	samples, err := runtime.Quality(runValue.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 3 {
		t.Fatalf("want 3 samples, got %d", len(samples))
	}
	want := []float64{16.0, 18.5, 21.0}
	for i, s := range samples {
		got := s.Values["protein"]
		t.Logf("sample %d: protein=%v moisture=%v raw=%q", i, got, s.Values["moisture"], string(s.Raw))
		if got != want[i] {
			t.Fatalf("sample %d protein = %v, want %v (early sample shows later content)", i, got, want[i])
		}
	}
}
