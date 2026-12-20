//go:build !functional && !integration

package signedupdatefirmware_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	suf "github.com/evcorehq/ocpp16messages/signedupdatefirmware"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_SignedUpdateFirmwareReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(sampleRetries)
	fields := suf.ReqFields{
		Retries:       &retries,
		RetryInterval: nil,
		RequestId:     testutil.Integer(sampleId),
		Firmware:      testutil.Firmware(),
	}
	req := suf.NewReq(fields)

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
