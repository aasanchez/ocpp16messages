//go:build bench

package benchmark

import (
	"strconv"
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
	duration := sampleDuration
	minChargingRate := sampleMinChargingRate
	startSchedule := sampleTimestamp

	return testutil.ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: "W",
		ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
			{
				StartPeriod:  sampleFirstPeriod,
				Limit:        sampleFirstLimit,
				NumberPhases: nil,
			},
			{
				StartPeriod:  sampleSecondPeriod,
				Limit:        sampleSecondLimit,
				NumberPhases: nil,
			},
		},
		MinChargingRate: &minChargingRate,
		StartSchedule:   &startSchedule,
	}
}

func BenchmarkClearChargingProfileReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	id := testutil.Integer(sampleId)
	connectorId := testutil.Integer(sampleId)
	purpose := types.ChargingProfilePurposeTypeTxProfile
	stackLevel := testutil.Integer(sampleStackLevel)
	fields := ccp.ReqFields{
		Id:                     &id,
		ConnectorId:            &connectorId,
		ChargingProfilePurpose: &purpose,
		StackLevel:             &stackLevel,
	}

	for b.Loop() {
		_, err := ccp.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetCompositeScheduleReq(b *testing.B) {
	b.ReportAllocs()

	unit := types.ChargingRateUnitTypeW
	fields := gcs.ReqFields{
		ConnectorId:      testutil.Integer(sampleId),
		Duration:         testutil.Integer(sampleDuration),
		ChargingRateUnit: &unit,
	}

	for b.Loop() {
		_, err := gcs.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetCompositeScheduleConf_WithSchedule(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(sampleId)
	scheduleStart := testutil.DateTime(sampleTimestamp)
	schedule := testutil.ChargingSchedule(scheduleInput())
	fields := gcs.ConfFields{
		Status:           types.GetCompositeScheduleStatusAccepted,
		ConnectorId:      &connectorId,
		ScheduleStart:    &scheduleStart,
		ChargingSchedule: &schedule,
	}

	for b.Loop() {
		_, err := gcs.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetDiagnosticsReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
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
		ConnectorId:   testutil.Integer(sampleId),
		ExpiryDate:    testutil.DateTime(sampleTimestamp),
		IdTag:         testutil.IdToken("TAG-1"),
		ParentIdTag:   &parentIdTag,
		ReservationId: testutil.Integer(sampleId),
	}

	for b.Loop() {
		_, err := reservenow.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSendLocalListReq_ManyEntries(b *testing.B) {
	b.ReportAllocs()

	entries := make([]testutil.AuthorizationDataInput, manyEntries)
	for index := range entries {
		entries[index] = testutil.AuthorizationDataInput{
			IdTag: "TAG-" + strconv.Itoa(index),
			IdTagInfo: &testutil.IdTagInfoInput{
				Status:      "Accepted",
				ExpiryDate:  nil,
				ParentIdTag: nil,
			},
		}
	}

	fields := sendlocallist.ReqFields{
		ListVersion:            testutil.Integer(sampleId),
		LocalAuthorizationList: testutil.AuthorizationDataList(entries),
		UpdateType:             types.UpdateTypeFull,
	}

	for b.Loop() {
		_, err := sendlocallist.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSetChargingProfileReq(b *testing.B) {
	b.ReportAllocs()

	fields := scp.ReqFields{
		ConnectorId: testutil.Integer(sampleId),
		CsChargingProfiles: testutil.ChargingProfile(
			testutil.ChargingProfileInput{
				ChargingProfileId:      sampleId,
				TransactionId:          nil,
				StackLevel:             sampleStackLevel,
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
		_, err := scp.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTriggerMessageReq(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(sampleId)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerStatusNotification,
		ConnectorId:      &connectorId,
	}

	for b.Loop() {
		_, err := triggermessage.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUpdateFirmwareReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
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
