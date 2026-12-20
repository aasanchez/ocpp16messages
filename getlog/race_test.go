//go:build !functional && !integration

package getlog_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/getlog"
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

func TestRace_GetLogReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(sampleRetries)
	fields := getlog.ReqFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(sampleId),
		Retries:       &retries,
		RetryInterval: nil,
		Log:           testutil.LogParameters(),
	}

	req, err := getlog.NewReq(fields)
	if err != nil {
		t.Fatalf("getlog.NewReq: %v", err)
	}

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
