package grinder

import (
	"time"
)

func Execute(operation func() error, cleanup *Cleanup, now time.Time) (err error) {
	defer func() {
		err = cleanup.Stop(now)
	}()
	return operation()
}
