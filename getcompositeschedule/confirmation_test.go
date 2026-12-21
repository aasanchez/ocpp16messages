//go:build !functional && !integration

package getcompositeschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testConnectorId     = 1
	testScheduleStart   = "2025-01-02T15:00:00Z"
	testLimit           = 16.0
	scheduleStartPeriod = 0
)

func schedule() types.ChargingSchedule {
	return testutil.ChargingSchedule(testutil.ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: "A",
		ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
			{
				StartPeriod:  scheduleStartPeriod,
				Limit:        testLimit,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	})
}

// A change to a pointer the caller passed in does not change the message.
func TestNewConf(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(testConnectorId)
	scheduleStart := testutil.DateTime(testScheduleStart)
	chargingSchedule := schedule()
	fields := getcompositeschedule.ConfFields{
		Status:           types.GetCompositeScheduleStatusAccepted,
		ConnectorId:      &connectorId,
		ScheduleStart:    &scheduleStart,
		ChargingSchedule: &chargingSchedule,
	}

	conf, err := getcompositeschedule.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.ChargingSchedule = types.ChargingSchedule{}

	unit := conf.ChargingSchedule().ChargingRateUnit()
	if unit != types.ChargingRateUnitTypeA {
		t.Errorf(testutil.ErrorMismatch, types.ChargingRateUnitTypeA, unit)
	}

	if got := conf.ScheduleStart().String(); got != testScheduleStart {
		t.Errorf(testutil.ErrorMismatch, testScheduleStart, got)
	}

	if got := conf.ConnectorId().Value(); got != testConnectorId {
		t.Errorf(testutil.ErrorMismatchValue, testConnectorId, got)
	}
}

// Section 6.22: if status is "Rejected", the other fields may be absent.
func TestNewConf_Rejected(t *testing.T) {
	t.Parallel()

	conf, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
		Status:           types.GetCompositeScheduleStatusRejected,
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if conf.ChargingSchedule() != nil {
		t.Errorf("ChargingSchedule() = %v, want nil", conf.ChargingSchedule())
	}
}

// NewConf reports every rule that the fields break, each with the path of
// its field.
func TestNewConf_Errors(t *testing.T) {
	t.Parallel()

	chargingSchedule := types.ChargingSchedule{}

	_, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
		Status:           "",
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: &chargingSchedule,
	})

	testutil.AssertFields(
		t, err, types.ErrEmptyValue,
		"status",
		"chargingSchedule.chargingRateUnit",
		"chargingSchedule.chargingSchedulePeriod",
	)
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
		Status:           "Invalid",
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
