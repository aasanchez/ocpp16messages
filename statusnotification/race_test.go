//go:build !functional && !integration

package statusnotification_test

import (
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// sampleZero is a connectorId of the whole Charge Point, a meterStart,
	// a stackLevel, a startPeriod or a listVersion.
	sampleZero = 0
)

func TestRace_StatusNotificationReq(t *testing.T) {
	t.Parallel()

	info := testutil.CiString50("info")
	fields := statusnotification.ReqFields{
		ConnectorId:     testutil.Integer(sampleZero),
		ErrorCode:       types.ChargePointErrorCodeNoError,
		Info:            &info,
		Status:          types.ChargePointStatusAvailable,
		Timestamp:       nil,
		VendorId:        nil,
		VendorErrorCode: nil,
	}

	req, err := statusnotification.NewReq(fields)
	if err != nil {
		t.Fatalf("statusnotification.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Info = testutil.CiString50(strconv.Itoa(iteration))

			return nil
		}

		_ = req.Info().String()

		return nil
	})
}

// TestRace_StatusNotificationConf builds StatusNotification.conf from many
// goroutines at once.
func TestRace_StatusNotificationConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = statusnotification.NewConf()

		return nil
	})
}
