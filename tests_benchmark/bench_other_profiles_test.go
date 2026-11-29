//go:build bench

package benchmark

import (
	"fmt"
	"testing"

	ccp "github.com/aasanchez/ocpp16messages/clearchargingprofile"
	gcs "github.com/aasanchez/ocpp16messages/getcompositeschedule"
	"github.com/aasanchez/ocpp16messages/getdiagnostics"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/reservenow"
	"github.com/aasanchez/ocpp16messages/sendlocallist"
	scp "github.com/aasanchez/ocpp16messages/setchargingprofile"
	"github.com/aasanchez/ocpp16messages/triggermessage"
	"github.com/aasanchez/ocpp16messages/updatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

// The benchmarks below measure the constructors of the other profiles that
// check a rule or copy memory. A constructor that only stores its fields is
// not measured.

const manyEntries = 100

func scheduleInput() testutil.ChargingScheduleInput {
	duration := 3600
	minChargingRate := 6.0
	startSchedule := sampleTimestamp

	return testutil.ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: "W",
		ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
			{StartPeriod: 0, Limit: 11000.0, NumberPhases: nil},
			{StartPeriod: 1800, Limit: 7400.0, NumberPhases: nil},
		},
		MinChargingRate: &minChargingRate,
		StartSchedule:   &startSchedule,
	}
}

func BenchmarkClearChargingProfileReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	id := testutil.Integer(1)
	connectorId := testutil.Integer(1)
	purpose := types.ChargingProfilePurposeTypeTxProfile
	stackLevel := testutil.Integer(0)
	fields := ccp.ReqFields{
		Id:                     &id,
		ConnectorId:            &connectorId,
		ChargingProfilePurpose: &purpose,
		StackLevel:             &stackLevel,
	}

	for b.Loop() {
		if _, err := ccp.NewReq(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetCompositeScheduleReq(b *testing.B) {
	b.ReportAllocs()

	unit := types.ChargingRateUnitTypeW
	fields := gcs.ReqFields{
		ConnectorId:      testutil.Integer(1),
		Duration:         testutil.Integer(3600),
		ChargingRateUnit: &unit,
	}

	for b.Loop() {
		if _, err := gcs.NewReq(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetCompositeScheduleConf_WithSchedule(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(1)
	scheduleStart := testutil.DateTime(sampleTimestamp)
	schedule := testutil.ChargingSchedule(scheduleInput())
	fields := gcs.ConfFields{
		Status:           types.GetCompositeScheduleStatusAccepted,
		ConnectorId:      &connectorId,
		ScheduleStart:    &scheduleStart,
		ChargingSchedule: &schedule,
	}

	for b.Loop() {
		if _, err := gcs.NewConf(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetDiagnosticsReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(3)
	retryInterval := testutil.Integer(60)
	startTime := testutil.DateTime(sampleTimestamp)
	stopTime := testutil.DateTime("2025-01-02T16:00:00Z")
	fields := getdiagnostics.ReqFields{
		Location:      "ftp://example.com/diagnostics/",
		Retries:       &retries,
		RetryInterval: &retryInterval,
		StartTime:     &startTime,
		StopTime:      &stopTime,
	}

	for b.Loop() {
		_ = getdiagnostics.NewReq(fields)
	}
}

func BenchmarkReserveNowReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	parentIdTag := testutil.IdToken("PARENT-1")
	fields := reservenow.ReqFields{
		ConnectorId:   testutil.Integer(1),
		ExpiryDate:    testutil.DateTime(sampleTimestamp),
		IdTag:         testutil.IdToken("TAG-1"),
		ParentIdTag:   &parentIdTag,
		ReservationId: testutil.Integer(1),
	}

	for b.Loop() {
		if _, err := reservenow.NewReq(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSendLocalListReq_ManyEntries(b *testing.B) {
	b.ReportAllocs()

	entries := make([]testutil.AuthorizationDataInput, 0, manyEntries)
	for i := range manyEntries {
		entries = append(entries, testutil.AuthorizationDataInput{
			IdTag: fmt.Sprintf("TAG-%d", i),
			IdTagInfo: &testutil.IdTagInfoInput{
				Status:      "Accepted",
				ExpiryDate:  nil,
				ParentIdTag: nil,
			},
		})
	}

	fields := sendlocallist.ReqFields{
		ListVersion:            testutil.Integer(1),
		LocalAuthorizationList: testutil.AuthorizationDataList(entries),
		UpdateType:             types.UpdateTypeFull,
	}

	for b.Loop() {
		if _, err := sendlocallist.NewReq(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSetChargingProfileReq(b *testing.B) {
	b.ReportAllocs()

	fields := scp.ReqFields{
		ConnectorId: testutil.Integer(1),
		CsChargingProfiles: testutil.ChargingProfile(
			testutil.ChargingProfileInput{
				ChargingProfileId:      1,
				TransactionId:          nil,
				StackLevel:             0,
				ChargingProfilePurpose: "TxDefaultProfile",
				ChargingProfileKind:    "Absolute",
				RecurrencyKind:         nil,
				ValidFrom:              nil,
				ValidTo:                nil,
				ChargingSchedule:       scheduleInput(),
			},
		),
	}

	for b.Loop() {
		if _, err := scp.NewReq(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTriggerMessageReq(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(1)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerStatusNotification,
		ConnectorId:      &connectorId,
	}

	for b.Loop() {
		if _, err := triggermessage.NewReq(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUpdateFirmwareReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(3)
	retryInterval := testutil.Integer(60)
	fields := updatefirmware.ReqFields{
		Location:      "https://example.com/firmware.bin",
		Retries:       &retries,
		RetrieveDate:  testutil.DateTime(sampleTimestamp),
		RetryInterval: &retryInterval,
	}

	for b.Loop() {
		_ = updatefirmware.NewReq(fields)
	}
}
