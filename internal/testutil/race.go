package testutil

import (
	"sync"
	"sync/atomic"
	"testing"
)

const (
	// raceWorkers is the number of goroutines that RunConcurrent starts.
	raceWorkers = 16
	// raceIterations is the number of calls of each goroutine.
	raceIterations = 200
	// errorBuffer holds the first error of the workers.
	errorBuffer = 1
)

// RunConcurrent runs check raceIterations times in each of raceWorkers
// goroutines, and fails t with the first error that check returns. The
// race tests call it, so the race detector sees the calls overlap.
func RunConcurrent(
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
