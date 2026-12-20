//go:build !functional && !integration

package setchargingprofile_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	scp "github.com/evcorehq/ocpp16messages/setchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// sampleZero is a connectorId of the whole Charge Point, a meterStart,
	// a stackLevel, a startPeriod or a listVersion.
	sampleZero = 0
	// sampleLimit is a period limit in A.
	sampleLimit = 16.0
)

func TestRace_SetChargingProfileReq(t *testing.T) {
	t.Parallel()

	profile := testutil.ChargingProfile(testutil.ChargingProfileInput{
		ChargingProfileId:      sampleId,
		TransactionId:          nil,
		StackLevel:             sampleZero,
		ChargingProfilePurpose: "ChargePointMaxProfile",
		ChargingProfileKind:    absolute,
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

	testutil.RunConcurrent(t, func(_, _ int) error {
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

// TestRace_SetChargingProfileConf builds SetChargingProfile.conf from many
// goroutines at once.
func TestRace_SetChargingProfileConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := scp.NewConf(scp.ConfFields{
			Status: types.ChargingProfileStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("setchargingprofile.NewConf: %w", err)
		}

		return nil
	})
}
