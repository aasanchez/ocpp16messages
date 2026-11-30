//go:build race

package race

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/aasanchez/ocpp16messages/cancelreservation"
	ccp "github.com/aasanchez/ocpp16messages/clearchargingprofile"
	dsn "github.com/aasanchez/ocpp16messages/diagnosticsstatusnotification"
	fsn "github.com/aasanchez/ocpp16messages/firmwarestatusnotification"
	gcs "github.com/aasanchez/ocpp16messages/getcompositeschedule"
	"github.com/aasanchez/ocpp16messages/getdiagnostics"
	gllv "github.com/aasanchez/ocpp16messages/getlocallistversion"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/reservenow"
	"github.com/aasanchez/ocpp16messages/sendlocallist"
	scp "github.com/aasanchez/ocpp16messages/setchargingprofile"
	"github.com/aasanchez/ocpp16messages/triggermessage"
	"github.com/aasanchez/ocpp16messages/updatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

// The tests below change the fields the caller passed in (worker 0) while
// the other workers read the message, as in race_core_charge_point_test.go.

const testTimestamp = "2025-01-02T15:00:00Z"

func chargingSchedule() types.ChargingSchedule {
	return testutil.ChargingSchedule(testutil.ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: "A",
		ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
			{StartPeriod: sampleZero, Limit: sampleLimit, NumberPhases: nil},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	})
}

func TestRace_TriggerMessageReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(sampleId)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerHeartbeat,
		ConnectorId:      &connectorId,
	}

	req, err := triggermessage.NewReq(fields)
	if err != nil {
		t.Fatalf("triggermessage.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ConnectorId = testutil.Integer(iteration)

			return nil
		}

		if got := req.ConnectorId().Value(); got != sampleId {
			return fmt.Errorf("%w: ConnectorId() = %d, want 1", errChanged, got)
		}

		return nil
	})
}

func TestRace_ReserveNowReq(t *testing.T) {
	t.Parallel()

	parentIdTag := testutil.IdToken("PARENT-1")
	fields := reservenow.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		ExpiryDate:    testutil.DateTime(testTimestamp),
		IdTag:         testutil.IdToken(sampleIdTag),
		ParentIdTag:   &parentIdTag,
		ReservationId: testutil.Integer(sampleId),
	}

	req, err := reservenow.NewReq(fields)
	if err != nil {
		t.Fatalf("reservenow.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ParentIdTag = testutil.IdToken(strconv.Itoa(iteration))

			return nil
		}

		if got := req.ParentIdTag().String(); got != "PARENT-1" {
			return fmt.Errorf(
				"%w: ParentIdTag() = %q, want PARENT-1",
				errChanged, got,
			)
		}

		return nil
	})
}

func TestRace_UpdateFirmwareReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(sampleRetries)
	fields := updatefirmware.ReqFields{
		Location:      "https://example.com/firmware.bin",
		Retries:       &retries,
		RetrieveDate:  testutil.DateTime(testTimestamp),
		RetryInterval: nil,
	}
	req := updatefirmware.NewReq(fields)

	runConcurrent(t, func(worker, iteration int) error {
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

func TestRace_GetDiagnosticsReq(t *testing.T) {
	t.Parallel()

	startTime := testutil.DateTime(testTimestamp)
	fields := getdiagnostics.ReqFields{
		Location:      "ftp://example.com/diagnostics/",
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     &startTime,
		StopTime:      nil,
	}
	req := getdiagnostics.NewReq(fields)

	runConcurrent(t, func(worker, _ int) error {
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

func TestRace_GetCompositeScheduleConf(t *testing.T) {
	t.Parallel()

	schedule := chargingSchedule()
	fields := gcs.ConfFields{
		Status:           types.GetCompositeScheduleStatusAccepted,
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: &schedule,
	}

	conf, err := gcs.NewConf(fields)
	if err != nil {
		t.Fatalf("getcompositeschedule.NewConf: %v", err)
	}

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			*fields.ChargingSchedule = types.ChargingSchedule{}

			return nil
		}

		unit := conf.ChargingSchedule().ChargingRateUnit()
		if unit != types.ChargingRateUnitTypeA {
			return fmt.Errorf(
				"%w: ChargingRateUnit() = %q, want A",
				errChanged, unit,
			)
		}

		return nil
	})
}

func TestRace_ClearChargingProfileReq(t *testing.T) {
	t.Parallel()

	purpose := types.ChargingProfilePurposeTypeTxProfile
	fields := ccp.ReqFields{
		Id:                     nil,
		ConnectorId:            nil,
		ChargingProfilePurpose: &purpose,
		StackLevel:             nil,
	}

	req, err := ccp.NewReq(fields)
	if err != nil {
		t.Fatalf("clearchargingprofile.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			*fields.ChargingProfilePurpose = types.
				ChargingProfilePurposeTypeTxDefaultProfile

			return nil
		}

		got := *req.ChargingProfilePurpose()
		if got != types.ChargingProfilePurposeTypeTxProfile {
			return fmt.Errorf(
				"%w: ChargingProfilePurpose() = %q",
				errChanged, got,
			)
		}

		return nil
	})
}

func TestRace_SendLocalListReq(t *testing.T) {
	t.Parallel()

	info := &testutil.IdTagInfoInput{
		Status:      acceptedStatus,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	}
	fields := sendlocallist.ReqFields{
		ListVersion: testutil.Integer(sampleId),
		LocalAuthorizationList: testutil.AuthorizationDataList(
			[]testutil.AuthorizationDataInput{
				{IdTag: sampleIdTag, IdTagInfo: info},
			},
		),
		UpdateType: types.UpdateTypeFull,
	}

	req, err := sendlocallist.NewReq(fields)
	if err != nil {
		t.Fatalf("sendlocallist.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			list := fields.LocalAuthorizationList
			list[firstIndex] = types.AuthorizationData{}

			return nil
		}

		got := req.LocalAuthorizationList()[firstIndex].IdTag().String()
		if got != sampleIdTag {
			return fmt.Errorf("%w: IdTag() = %q, want TAG-1", errChanged, got)
		}

		return nil
	})
}

func TestRace_SetChargingProfileReq(t *testing.T) {
	t.Parallel()

	profile := testutil.ChargingProfile(testutil.ChargingProfileInput{
		ChargingProfileId:      sampleId,
		TransactionId:          nil,
		StackLevel:             sampleZero,
		ChargingProfilePurpose: "ChargePointMaxProfile",
		ChargingProfileKind:    "Absolute",
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: testutil.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "A",
			ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
				{
					StartPeriod:  sampleZero,
					Limit:        sampleLimit,
					NumberPhases: nil,
				},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	})

	runConcurrent(t, func(_, _ int) error {
		req, err := scp.NewReq(scp.ReqFields{
			ConnectorId:        testutil.Integer(sampleZero),
			CsChargingProfiles: profile,
		})
		if err != nil {
			return fmt.Errorf("setchargingprofile.NewReq: %w", err)
		}

		_ = req.CsChargingProfiles().ChargingSchedule().ChargingSchedulePeriod()

		return nil
	})
}

// TestRace_OtherProfilesValueMessages builds the messages of the other
// profiles that hold only values, with no pointer or list, from many
// goroutines at once.
func TestRace_OtherProfilesValueMessages(t *testing.T) {
	t.Parallel()

	runConcurrent(t, func(_, _ int) error {
		_ = cancelreservation.NewReq(cancelreservation.ReqFields{
			ReservationId: testutil.Integer(sampleId),
		})
		_ = gllv.NewReq()
		_ = gllv.NewConf(gllv.ConfFields{
			ListVersion: testutil.Integer(sampleZero),
		})
		_ = dsn.NewConf()
		_ = fsn.NewConf()
		_ = updatefirmware.NewConf()

		_, errCancel := cancelreservation.NewConf(cancelreservation.ConfFields{
			Status: types.CancelReservationStatusAccepted,
		})
		_, errDiagnostics := dsn.NewReq(dsn.ReqFields{
			Status: types.DiagnosticsStatusUploaded,
		})
		_, errFirmware := fsn.NewReq(fsn.ReqFields{
			Status: types.FirmwareStatusDownloaded,
		})
		_, errClear := ccp.NewConf(ccp.ConfFields{
			Status: types.ClearChargingProfileStatusAccepted,
		})
		_, errReserve := reservenow.NewConf(reservenow.ConfFields{
			Status: types.ReservationStatusAccepted,
		})
		_, errSend := sendlocallist.NewConf(sendlocallist.ConfFields{
			Status: types.UpdateStatusAccepted,
		})
		_, errSet := scp.NewConf(scp.ConfFields{
			Status: types.ChargingProfileStatusAccepted,
		})
		_, errTrigger := triggermessage.NewConf(triggermessage.ConfFields{
			Status: types.TriggerMessageStatusAccepted,
		})
		_, errSchedule := gcs.NewReq(gcs.ReqFields{
			ConnectorId:      testutil.Integer(sampleId),
			Duration:         testutil.Integer(sampleDuration),
			ChargingRateUnit: nil,
		})

		return errors.Join(errCancel, errDiagnostics, errFirmware, errClear,
			errReserve, errSend, errSet, errTrigger, errSchedule)
	})
}
