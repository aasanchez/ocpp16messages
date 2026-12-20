//go:build !functional && !integration

package bootnotification_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
)

func TestRace_BootNotificationReq(t *testing.T) {
	t.Parallel()

	firmware := testutil.CiString50("1.0")
	fields := bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        testutil.CiString20("Model"),
		ChargePointSerialNumber: nil,
		ChargePointVendor:       testutil.CiString20("Vendor"),
		FirmwareVersion:         &firmware,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	}
	req := bootnotification.NewReq(fields)

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			value := strconv.Itoa(iteration)
			*fields.FirmwareVersion = testutil.CiString50(value)

			return nil
		}

		_ = req.FirmwareVersion().String()

		return nil
	})
}

const (
	// raceId is the id that the test builds.
	raceId = 1
	// raceTimestamp is the timestamp that the test builds.
	raceTimestamp = "2025-01-02T15:00:00Z"
)

// TestRace_BootNotificationConf builds BootNotification.conf from many
// goroutines at once.
func TestRace_BootNotificationConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := bootnotification.NewConf(bootnotification.ConfFields{
			CurrentTime: testutil.DateTime(raceTimestamp),
			Interval:    testutil.Integer(raceId),
			Status:      types.RegistrationStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("bootnotification.NewConf: %w", err)
		}

		return nil
	})
}
