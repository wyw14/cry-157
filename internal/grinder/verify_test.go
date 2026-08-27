package grinder

import (
	"errors"
	"testing"
	"time"
)

var errBearingOverheat = errors.New("bearing overheat")

func TestCleanupSuccessCannotEraseGrinderFailure(t *testing.T) {
	cleanup := NewCleanup()
	err := Execute(func() error { return errBearingOverheat }, cleanup, time.Now())
	if !errors.Is(err, errBearingOverheat) {
		t.Fatalf("primary grinder failure was lost: %v", err)
	}
}
