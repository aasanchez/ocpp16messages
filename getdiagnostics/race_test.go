//go:build !functional && !integration

package getdiagnostics_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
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

func TestRace_GetDiagnosticsReq(t *testing.T) {
	t.Parallel()

	startTime := testutil.DateTime(testTimestamp)
	fields := getdiagnostics.ReqFields{
		Location:      testLocation,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     &startTime,
		StopTime:      nil,
	}
	req := getdiagnostics.NewReq(fields)

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			*fields.StartTime = types.DateTime{}

			return nil
		}

		if got := req.StartTime().String(); got != testTimestamp {
			return fmt.Errorf(
				"%w: StartTime() = %q, want %s",
				errChanged, got, testTimestamp,
			)
		}

		return nil
	})
}
