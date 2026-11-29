//go:build race

package race

import (
	"errors"
	"fmt"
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
			{StartPeriod: 0, Limit: 16.0, NumberPhases: nil},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	})
}

func TestRace_TriggerMessageReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(1)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerHeartbeat,
		ConnectorId:      &connectorId,
	}

	req, err := triggermessage.NewReq(fields)
	if err != nil {
		t.Fatalf("triggermessage.NewReq: %v", err)
	}

	runConcurrent(t, raceWorkers, raceIterations, func(worker, iteration int) error {
		if worker == 0 {
			*fields.ConnectorId = testutil.Integer(iteration)

			return nil
		}

		if got := req.ConnectorId().Value(); got != 1 {
			return fmt.Errorf("ConnectorId() = %d, want 1", got)
		}

		return nil
	})
}

func TestRace_ReserveNowReq(t *testing.T) {
	t.Parallel()

	parentIdTag := testutil.IdToken("PARENT-1")
	fields := reservenow.ReqFields{
		ConnectorId:   testutil.Integer(1),
		ExpiryDate:    testutil.DateTime(testTimestamp),
		IdTag:         testutil.IdToken("TAG-1"),
		ParentIdTag:   &parentIdTag,
		ReservationId: testutil.Integer(1),
	}

	req, err := reservenow.NewReq(fields)
	if err != nil {
		t.Fatalf("reservenow.NewReq: %v", err)
	}

	runConcurrent(t, raceWorkers, raceIterations, func(worker, iteration int) error {
		if worker == 0 {
			*fields.ParentIdTag = testutil.IdToken(fmt.Sprint(iteration))

			return nil
		}

		if got := req.ParentIdTag().String(); got != "PARENT-1" {
			return fmt.Errorf("ParentIdTag() = %q, want PARENT-1", got)
		}

		return nil
	})
}

func TestRace_UpdateFirmwareReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(3)
	fields := updatefirmware.ReqFields{
		Location:      "https://example.com/firmware.bin",
		Retries:       &retries,
		RetrieveDate:  testutil.DateTime(testTimestamp),
		RetryInterval: nil,
	}
	req := updatefirmware.NewReq(fields)

	runConcurrent(t, raceWorkers, raceIterations, func(worker, iteration int) error {
		if worker == 0 {
			*fields.Retries = testutil.Integer(iteration)

			return nil
		}

		if got := req.Retries().Value(); got != 3 {
			return fmt.Errorf("Retries() = %d, want 3", got)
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

	runConcurrent(t, raceWorkers, raceIterations, func(worker, _ int) error {
		if worker == 0 {
			*fields.StartTime = types.DateTime{}

			return nil
		}

		if got := req.StartTime().String(); got != testTimestamp {
			return fmt.Errorf("StartTime() = %q, want %s", got, testTimestamp)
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

	runConcurrent(t, raceWorkers, raceIterations, func(worker, _ int) error {
		if worker == 0 {
			*fields.ChargingSchedule = types.ChargingSchedule{}

			return nil
		}

		unit := conf.ChargingSchedule().ChargingRateUnit()
		if unit != types.ChargingRateUnitTypeA {
			return fmt.Errorf("ChargingRateUnit() = %q, want A", unit)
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

	runConcurrent(t, raceWorkers, raceIterations, func(worker, _ int) error {
		if worker == 0 {
			*fields.ChargingProfilePurpose = types.
				ChargingProfilePurposeTypeTxDefaultProfile

			return nil
		}

		got := *req.ChargingProfilePurpose()
		if got != types.ChargingProfilePurposeTypeTxProfile {
			return fmt.Errorf("ChargingProfilePurpose() = %q", got)
		}

		return nil
	})
}

func TestRace_SendLocalListReq(t *testing.T) {
	t.Parallel()

	info := &testutil.IdTagInfoInput{
		Status:      "Accepted",
		ExpiryDate:  nil,
		ParentIdTag: nil,
	}
	fields := sendlocallist.ReqFields{
		ListVersion: testutil.Integer(1),
		LocalAuthorizationList: testutil.AuthorizationDataList(
			[]testutil.AuthorizationDataInput{
				{IdTag: "TAG-1", IdTagInfo: info},
			},
		),
		UpdateType: types.UpdateTypeFull,
	}

	req, err := sendlocallist.NewReq(fields)
	if err != nil {
		t.Fatalf("sendlocallist.NewReq: %v", err)
	}

	runConcurrent(t, raceWorkers, raceIterations, func(worker, _ int) error {
		if worker == 0 {
			fields.LocalAuthorizationList[0] = types.AuthorizationData{}

			return nil
		}

		got := req.LocalAuthorizationList()[0].IdTag().String()
		if got != "TAG-1" {
			return fmt.Errorf("IdTag() = %q, want TAG-1", got)
		}

		return nil
	})
}

func TestRace_SetChargingProfileReq(t *testing.T) {
	t.Parallel()

	profile := testutil.ChargingProfile(testutil.ChargingProfileInput{
		ChargingProfileId:      1,
		TransactionId:          nil,
		StackLevel:             0,
		ChargingProfilePurpose: "ChargePointMaxProfile",
		ChargingProfileKind:    "Absolute",
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: testutil.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "A",
			ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: 16.0, NumberPhases: nil},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	})

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		req, err := scp.NewReq(scp.ReqFields{
			ConnectorId:        testutil.Integer(0),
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

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_ = cancelreservation.NewReq(cancelreservation.ReqFields{
			ReservationId: testutil.Integer(1),
		})
		_ = gllv.NewReq()
		_ = gllv.NewConf(gllv.ConfFields{ListVersion: testutil.Integer(0)})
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
			ConnectorId:      testutil.Integer(1),
			Duration:         testutil.Integer(3600),
			ChargingRateUnit: nil,
		})

		return errors.Join(errCancel, errDiagnostics, errFirmware, errClear,
			errReserve, errSend, errSet, errTrigger, errSchedule)
	})
}
