//go:build !functional && !integration

package datatransfer_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// samplePayload is the DataTransfer data that the tests build.
	samplePayload = "payload"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_DataTransferReq(t *testing.T) {
	t.Parallel()

	data := samplePayload
	fields := datatransfer.ReqFields{
		VendorId:  testutil.CiString255("Vendor-1"),
		MessageId: nil,
		Data:      &data,
	}
	req := datatransfer.NewReq(fields)

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Data = fmt.Sprintf("payload-%d", iteration)

			return nil
		}

		if *req.Data() != samplePayload {
			return fmt.Errorf(
				"%w: Data() = %q, want payload",
				errChanged, *req.Data(),
			)
		}

		return nil
	})
}

func TestRace_DataTransferConf(t *testing.T) {
	t.Parallel()

	data := samplePayload
	fields := datatransfer.ConfFields{
		Status: types.DataTransferStatusAccepted,
		Data:   &data,
	}

	conf, err := datatransfer.NewConf(fields)
	if err != nil {
		t.Fatalf("datatransfer.NewConf: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Data = fmt.Sprintf("payload-%d", iteration)

			return nil
		}

		_ = *conf.Data()

		return nil
	})
}
