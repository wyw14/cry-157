package die

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDieBusyIdentityReachesRunRetryPolicy(t *testing.T) {
	sessions := NewSessions()
	if _, err := sessions.Acquire("D4.0", uuid.New(), time.Now()); err != nil {
		t.Fatal(err)
	}
	_, err := sessions.Acquire("D4.0", uuid.New(), time.Now())
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("busy identity was lost: %v", err)
	}
}
