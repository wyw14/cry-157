package grinder

import (
	"fmt"
	"time"
)

func Execute(operation func() error, cleanup *Cleanup, now time.Time) error {
	operationErr := operation()
	cleanupErr := cleanup.Stop(now)
	if operationErr != nil && cleanupErr != nil {
		return fmt.Errorf("grinder failed: %w; cleanup: %v", operationErr, cleanupErr)
	}
	if operationErr != nil {
		return operationErr
	}
	return cleanupErr
}
