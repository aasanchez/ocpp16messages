//go:build fuzz

package fuzz

import (
	"errors"
	"testing"
	"time"

	gc "github.com/aasanchez/ocpp16messages/getcompositeschedule"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

func FuzzGetCompositeScheduleConf(f *testing.F) {
	f.Add(
		types.GetCompositeScheduleStatusAccepted.String(),
		false,
		0,
		false,
		"",
		false,
		"",
	)
	f.Add(
		types.GetCompositeScheduleStatusRejected.String(),
		true,
		1,
		true,
		"2025-01-15T10:30:00Z",
		true,
		types.ChargingRateUnitTypeW.String(),
	)
	f.Add(
		"invalid-status",
		false,
		0,
		false,
		"",
		false,
		"",
	)
	f.Add(
		types.GetCompositeScheduleStatusAccepted.String(),
		true,
		-1,
		true,
		"bad-timestamp",
		true,
		"invalid-unit",
	)

	f.Fuzz(func(
		t *testing.T,
		status string,
		hasConnectorId bool,
		connectorId int,
		hasScheduleStart bool,
		scheduleStart string,
		hasChargingSchedule bool,
		chargingRateUnit string,
	) {
		if len(status) > maxFuzzLen ||
			len(scheduleStart) > maxFuzzLen ||
			len(chargingRateUnit) > maxFuzzLen {
			t.Skip()
		}

		var connectorIdPtr *int
		if hasConnectorId {
			connectorIdPtr = &connectorId
		}

		var scheduleStartPtr *string
		if hasScheduleStart {
			scheduleStartPtr = &scheduleStart
		}

		var chargingSchedulePtr *types.ChargingSchedule
		if hasChargingSchedule {
			chargingSchedule, err := testutil.BuildChargingSchedule(
				testutil.ChargingScheduleInput{
					ChargingRateUnit: chargingRateUnit,
					ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
						{
							StartPeriod:  0,
							Limit:        0,
							NumberPhases: nil,
						},
					},
				},
			)
			if err != nil {
				// ocpp16types owns the ChargingSchedule rules.
				return
			}

			chargingSchedulePtr = &chargingSchedule
		}

		conf, err := gc.Conf(gc.ConfInput{
			Status:           status,
			ConnectorId:      connectorIdPtr,
			ScheduleStart:    scheduleStartPtr,
			ChargingSchedule: chargingSchedulePtr,
		})
		if err != nil {
			if !errors.Is(err, types.ErrInvalidValue) && !errors.Is(err, types.ErrEmptyValue) {
				t.Fatalf(
					"error = %v, want wrapping ErrEmptyValue or ErrInvalidValue",
					err,
				)
			}

			return
		}

		if !conf.Status.IsValid() {
			t.Fatalf("Status = %q, want valid", conf.Status.String())
		}

		if hasConnectorId {
			if conf.ConnectorId == nil {
				t.Fatal("ConnectorId = nil, want non-nil")
			}
		} else if conf.ConnectorId != nil {
			t.Fatal("ConnectorId != nil, want nil")
		}

		if hasScheduleStart {
			if conf.ScheduleStart == nil {
				t.Fatal("ScheduleStart = nil, want non-nil")
			}
			if conf.ScheduleStart.Value().Location() != time.UTC {
				t.Fatalf(
					"ScheduleStart location = %v, want UTC",
					conf.ScheduleStart.Value().Location(),
				)
			}
		} else if conf.ScheduleStart != nil {
			t.Fatal("ScheduleStart != nil, want nil")
		}

		if hasChargingSchedule {
			if conf.ChargingSchedule == nil {
				t.Fatal("ChargingSchedule = nil, want non-nil")
			}
			if len(conf.ChargingSchedule.ChargingSchedulePeriod()) == 0 {
				t.Fatal("ChargingSchedulePeriod is empty, want at least one")
			}
		} else if conf.ChargingSchedule != nil {
			t.Fatal("ChargingSchedule != nil, want nil")
		}
	})
}
