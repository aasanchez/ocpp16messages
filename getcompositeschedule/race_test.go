//go:build !functional && !integration

package getcompositeschedule_test

import (
	"errors"
	"fmt"
	"testing"

	gcs "github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// sampleZero is a connectorId of the whole Charge Point, a meterStart,
	// a stackLevel, a startPeriod or a listVersion.
	sampleZero = 0
	// sampleLimit is a period limit in A.
	sampleLimit = 16.0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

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

	testutil.RunConcurrent(t, func(worker, _ int) error {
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

const (
	// raceId is the id that the test builds.
	raceId = 1
	// raceDuration is a duration in seconds.
	raceDuration = 3600
)

// TestRace_GetCompositeScheduleReq builds GetCompositeSchedule.req from many
// goroutines at once.
func TestRace_GetCompositeScheduleReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := gcs.NewReq(gcs.ReqFields{
			ConnectorId:      testutil.Integer(raceId),
			Duration:         testutil.Integer(raceDuration),
			ChargingRateUnit: nil,
		})
		if err != nil {
			return fmt.Errorf("getcompositeschedule.NewReq: %w", err)
		}

		return nil
	})
}
