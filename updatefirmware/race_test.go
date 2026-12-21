//go:build !functional && !integration

package updatefirmware_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

const testTimestamp = "2025-01-02T15:00:00Z"

func TestRace_UpdateFirmwareReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(sampleRetries)
	fields := updatefirmware.ReqFields{
		Location:      testLocation,
		Retries:       &retries,
		RetrieveDate:  testutil.DateTime(testTimestamp),
		RetryInterval: nil,
	}
	req := updatefirmware.NewReq(fields)

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Retries = testutil.Integer(iteration)

			return nil
		}

		if got := req.Retries().Value(); got != sampleRetries {
			return fmt.Errorf("%w: Retries() = %d, want 3", errChanged, got)
		}

		return nil
	})
}

// TestRace_UpdateFirmwareConf builds UpdateFirmware.conf from many goroutines
// at once.
func TestRace_UpdateFirmwareConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = updatefirmware.NewConf()

		return nil
	})
}
