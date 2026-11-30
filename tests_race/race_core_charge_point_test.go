//go:build race

package race

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/aasanchez/ocpp16messages/authorize"
	"github.com/aasanchez/ocpp16messages/bootnotification"
	"github.com/aasanchez/ocpp16messages/datatransfer"
	"github.com/aasanchez/ocpp16messages/heartbeat"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/metervalues"
	"github.com/aasanchez/ocpp16messages/starttransaction"
	"github.com/aasanchez/ocpp16messages/statusnotification"
	"github.com/aasanchez/ocpp16messages/stoptransaction"
	types "github.com/aasanchez/ocpp16types"
)

// The tests below change the fields the caller passed in (worker 0) while
// the other workers read the message. A message that shared memory with its
// fields would fail under the race detector.

const raceTimestamp = "2025-01-02T15:00:00Z"

func TestRace_DataTransferReq(t *testing.T) {
	t.Parallel()

	data := samplePayload
	fields := datatransfer.ReqFields{
		VendorId:  testutil.CiString255("Vendor-1"),
		MessageId: nil,
		Data:      &data,
	}
	req := datatransfer.NewReq(fields)

	runConcurrent(t, func(worker, iteration int) error {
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

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Data = fmt.Sprintf("payload-%d", iteration)

			return nil
		}

		_ = *conf.Data()

		return nil
	})
}

func TestRace_MeterValuesReq(t *testing.T) {
	t.Parallel()

	fields := metervalues.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		TransactionId: nil,
		MeterValue: []types.MeterValue{
			testutil.SimpleMeterValue(raceTimestamp, sampleMeterValue),
		},
	}

	req, err := metervalues.NewReq(fields)
	if err != nil {
		t.Fatalf("metervalues.NewReq: %v", err)
	}

	changed := testutil.SimpleMeterValue(raceTimestamp, "2")

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			fields.MeterValue[firstIndex] = changed

			return nil
		}

		got := req.MeterValue()[firstIndex].SampledValue()[firstIndex].Value()
		if got != "1" {
			return fmt.Errorf("%w: meterValue = %q, want 1", errChanged, got)
		}

		return nil
	})
}

func TestRace_StopTransactionReq(t *testing.T) {
	t.Parallel()

	reason := types.ReasonLocal
	fields := stoptransaction.ReqFields{
		IdTag:         nil,
		MeterStop:     testutil.Integer(sampleId),
		Timestamp:     testutil.DateTime(raceTimestamp),
		TransactionId: testutil.Integer(sampleId),
		Reason:        &reason,
		TransactionData: []types.MeterValue{
			testutil.SimpleMeterValue(raceTimestamp, sampleMeterValue),
		},
	}

	req, err := stoptransaction.NewReq(fields)
	if err != nil {
		t.Fatalf("stoptransaction.NewReq: %v", err)
	}

	changed := testutil.SimpleMeterValue(raceTimestamp, "2")

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			fields.TransactionData[firstIndex] = changed
			*fields.Reason = types.ReasonOther

			return nil
		}

		if *req.Reason() != types.ReasonLocal {
			return fmt.Errorf(
				"%w: Reason() = %q, want Local",
				errChanged, *req.Reason(),
			)
		}

		_ = req.TransactionData()

		return nil
	})
}

func TestRace_StopTransactionConf(t *testing.T) {
	t.Parallel()

	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      acceptedStatus,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})
	fields := stoptransaction.ConfFields{IdTagInfo: &info}

	conf, err := stoptransaction.NewConf(fields)
	if err != nil {
		t.Fatalf("stoptransaction.NewConf: %v", err)
	}

	blocked := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      "Blocked",
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			*fields.IdTagInfo = blocked

			return nil
		}

		if conf.IdTagInfo().Status() != types.AuthorizationStatusAccepted {
			return fmt.Errorf(
				"%w: status = %q, want Accepted",
				errChanged,
				conf.IdTagInfo().Status(),
			)
		}

		return nil
	})
}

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

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Info = testutil.CiString50(strconv.Itoa(iteration))

			return nil
		}

		_ = req.Info().String()

		return nil
	})
}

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

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			value := strconv.Itoa(iteration)
			*fields.FirmwareVersion = testutil.CiString50(value)

			return nil
		}

		_ = req.FirmwareVersion().String()

		return nil
	})
}

func TestRace_StartTransactionReq(t *testing.T) {
	t.Parallel()

	reservationId := testutil.Integer(sampleId)
	fields := starttransaction.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		IdTag:         testutil.IdToken(sampleIdTag),
		MeterStart:    testutil.Integer(sampleZero),
		ReservationId: &reservationId,
		Timestamp:     testutil.DateTime(raceTimestamp),
	}

	req, err := starttransaction.NewReq(fields)
	if err != nil {
		t.Fatalf("starttransaction.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ReservationId = testutil.Integer(iteration)

			return nil
		}

		if req.ReservationId().Value() != sampleId {
			return fmt.Errorf(
				"%w: ReservationId() = %v, want 1",
				errChanged, req.ReservationId(),
			)
		}

		return nil
	})
}

// TestRace_ValueMessages builds the messages that hold only values, with no
// pointer or list, from many goroutines at once.
func TestRace_ValueMessages(t *testing.T) {
	t.Parallel()

	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      acceptedStatus,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})

	runConcurrent(t, func(_, _ int) error {
		_ = authorize.NewReq(authorize.ReqFields{
			IdTag: testutil.IdToken(sampleIdTag),
		})
		_ = heartbeat.NewReq()
		_ = heartbeat.NewConf(heartbeat.ConfFields{
			CurrentTime: testutil.DateTime(raceTimestamp),
		})
		_ = metervalues.NewConf()
		_ = statusnotification.NewConf()

		_, err := authorize.NewConf(authorize.ConfFields{IdTagInfo: info})
		if err != nil {
			return fmt.Errorf("authorize.NewConf: %w", err)
		}

		_, err = starttransaction.NewConf(starttransaction.ConfFields{
			IdTagInfo:     info,
			TransactionId: testutil.Integer(sampleId),
		})
		if err != nil {
			return fmt.Errorf("starttransaction.NewConf: %w", err)
		}

		_, err = bootnotification.NewConf(bootnotification.ConfFields{
			CurrentTime: testutil.DateTime(raceTimestamp),
			Interval:    testutil.Integer(sampleId),
			Status:      types.RegistrationStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("bootnotification.NewConf: %w", err)
		}

		return nil
	})
}
