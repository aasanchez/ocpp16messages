//go:build !functional && !integration

package setchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	scp "github.com/evcorehq/ocpp16messages/setchargingprofile"
)

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
	// sampleStackLevel is the lowest stackLevel.
	sampleStackLevel = 0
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
				ChargingProfileKind:    absolute,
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
