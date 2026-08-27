package service

import (
	"testing"
	"time"
)

func TestInfrastructureIsConnected(t *testing.T) {
	runtime, err := Bootstrap(t.TempDir(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err = runtime.ValidateInfrastructure(); err != nil {
		t.Fatal(err)
	}
	if len(runtime.Formulas()) == 0 || len(runtime.Equipment()) == 0 {
		t.Fatal("runtime components are not visible")
	}
}
