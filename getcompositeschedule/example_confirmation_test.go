package getcompositeschedule_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/getcompositeschedule"
	types "github.com/aasanchez/ocpp16types"
)

const (
	exampleConnectorIdConf   = 1
	exampleScheduleStartConf = "2025-01-15T10:00:00Z"
	exampleDurationConf      = 3600
	exampleStartPeriodConf   = 0
	exampleLimitConf         = "32.0"
	statusLabel              = "Status:"
)

// ExampleConf demonstrates creating a GetCompositeSchedule.conf message
// with status Accepted and no optional fields.
func ExampleConf() {
	conf, err := getcompositeschedule.Conf(getcompositeschedule.ConfInput{
		Status:           "Accepted",
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(statusLabel, conf.Status.String())
	// Output:
	// Status: Accepted
}

// ExampleConf_rejected demonstrates creating a GetCompositeSchedule.conf
// message with status Rejected.
func ExampleConf_rejected() {
	conf, err := getcompositeschedule.Conf(getcompositeschedule.ConfInput{
		Status:           "Rejected",
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(statusLabel, conf.Status.String())
	// Output:
	// Status: Rejected
}

// ExampleConf_withAllFields demonstrates creating a GetCompositeSchedule.conf
// message with all optional fields including a composite charging schedule.
func ExampleConf_withAllFields() { //nolint:funlen // Shows every build step.
	startPeriod, err := types.NewInteger(exampleStartPeriodConf)
	if err != nil {
		fmt.Println(err)

		return
	}

	limit, err := types.NewDecimal(exampleLimitConf)
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  startPeriod,
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	duration, err := types.NewInteger(exampleDurationConf)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               &duration,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId := exampleConnectorIdConf
	scheduleStart := exampleScheduleStartConf

	conf, err := getcompositeschedule.Conf(getcompositeschedule.ConfInput{
		Status:           "Accepted",
		ConnectorId:      &connectorId,
		ScheduleStart:    &scheduleStart,
		ChargingSchedule: &schedule,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(statusLabel, conf.Status.String())
	fmt.Println("ConnectorId:", conf.ConnectorId.Value())
	fmt.Println("Periods:", len(conf.ChargingSchedule.ChargingSchedulePeriod()))
	// Output:
	// Status: Accepted
	// ConnectorId: 1
	// Periods: 1
}

// ExampleConf_invalidStatus demonstrates the error returned when
// an invalid status is provided.
func ExampleConf_invalidStatus() {
	_, err := getcompositeschedule.Conf(getcompositeschedule.ConfInput{
		Status:           "Invalid",
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})
	if err != nil {
		fmt.Println("Error: invalid status")
	}
	// Output:
	// Error: invalid status
}
