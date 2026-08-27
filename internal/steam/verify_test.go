package steam

import "testing"

func TestHealthySteamDoesNotBecomeTypedNilError(t *testing.T) {
	if err := Inspect(HealthyReading()); err != nil {
		t.Fatalf("healthy steam became an error: %v", err)
	}
}
