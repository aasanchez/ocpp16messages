//go:build race

package race

import (
	"fmt"
	"testing"

	dt "github.com/aasanchez/ocpp16messages/datatransfer"
)

func TestRace_DataTransferReqDataIsolatedFromInputPointer(t *testing.T) {
	t.Parallel()

	data := "payload"

	message, err := dt.Req(dt.ReqInput{
		VendorId:  "Vendor-1",
		MessageId: nil,
		Data:      &data,
	})
	if err != nil {
		t.Fatalf("DataTransfer.Req: %v", err)
	}

	if message.Data == nil {
		t.Fatalf("DataTransfer.Req: expected Data to be non-nil")
	}

	runConcurrent(t, raceWorkers, raceIterations, func(worker int, iteration int) error {
		if worker == 0 {
			data = fmt.Sprintf("payload-%d", iteration)
			return nil
		}

		_ = *message.Data
		return nil
	})
}

func TestRace_DataTransferConfDataIsolatedFromInputPointer(t *testing.T) {
	t.Parallel()

	data := "payload"

	message, err := dt.Conf(dt.ConfInput{Status: "Accepted", Data: &data})
	if err != nil {
		t.Fatalf("DataTransfer.Conf: %v", err)
	}

	if message.Data == nil {
		t.Fatalf("DataTransfer.Conf: expected Data to be non-nil")
	}

	runConcurrent(t, raceWorkers, raceIterations, func(worker int, iteration int) error {
		if worker == 0 {
			data = fmt.Sprintf("payload-%d", iteration)
			return nil
		}

		_ = *message.Data
		return nil
	})
}
