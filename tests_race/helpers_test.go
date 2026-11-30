//go:build race

package race

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

const (
	raceWorkers    = 16
	raceIterations = 200

	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// firstIndex is the index of the first element of a list.
	firstIndex = 0
	// sampleId is the connectorId, id, listVersion, reservationId or
	// transactionId that the tests build.
	sampleId = 1
	// sampleZero is a connectorId of the whole Charge Point, a meterStart,
	// a stackLevel, a startPeriod or a listVersion.
	sampleZero = 0
	// sampleRetries is a retries setting.
	sampleRetries = 3
	// sampleDuration is a duration in seconds.
	sampleDuration = 3600
	// sampleLimit is a period limit in A.
	sampleLimit = 16.0
	// sampleIdTag is the idTag that the tests build.
	sampleIdTag = "TAG-1"
	// samplePayload is the DataTransfer data that the tests build.
	samplePayload = "payload"
	// sampleMeterValue is the sampled value that the tests build.
	sampleMeterValue = "1"
	// sampleConfigurationKey is a standard configuration key.
	sampleConfigurationKey = "HeartbeatInterval"
	// errorBuffer holds the first error of the workers.
	errorBuffer = 1
	// acceptedStatus is the Accepted value of the status enumerations.
	acceptedStatus = "Accepted"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

// runConcurrent runs fn raceIterations times in each of raceWorkers
// goroutines, and fails t with the first error that fn returns.
func runConcurrent(
	t *testing.T,
	check func(worker int, iteration int) error,
) {
	t.Helper()

	var (
		group      sync.WaitGroup
		shouldStop atomic.Bool
	)

	errs := make(chan error, errorBuffer)

	for worker := range raceWorkers {
		group.Go(func() {
			err := runWorker(worker, &shouldStop, check)
			if err != nil {
				shouldStop.Store(true)
				report(errs, err)
			}
		})
	}

	group.Wait()

	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
}

// report keeps err when errs has room, and drops it otherwise.
func report(errs chan<- error, err error) {
	select {
	case errs <- err:
	default:
	}
}

// runWorker calls check for each iteration of one worker, until check
// fails or another worker failed.
func runWorker(
	worker int,
	shouldStop *atomic.Bool,
	check func(worker int, iteration int) error,
) error {
	for iteration := range raceIterations {
		if shouldStop.Load() {
			return nil
		}

		err := check(worker, iteration)
		if err != nil {
			return err
		}
	}

	return nil
}
