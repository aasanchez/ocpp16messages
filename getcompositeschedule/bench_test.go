//go:build !functional && !integration

package getcompositeschedule_test

import (
	"testing"

	gcs "github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
	// sampleDuration is a schedule duration in seconds.
	sampleDuration = 3600
	// sampleMinChargingRate is a minChargingRate in W.
	sampleMinChargingRate = 6.0
	// sampleFirstPeriod and sampleSecondPeriod are startPeriod values in
	// seconds.
	sampleFirstPeriod  = 0
	sampleSecondPeriod = 1800
	// sampleFirstLimit and sampleSecondLimit are period limits in W.
	sampleFirstLimit  = 11000.0
	sampleSecondLimit = 7400.0
)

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
