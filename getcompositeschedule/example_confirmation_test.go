//go:build !functional && !integration

package getcompositeschedule_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a GetCompositeSchedule.conf message with status
// Rejected. Section 6.22: if status is "Rejected", the other fields may be
// absent.
func ExampleNewConf() {
	conf, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
		Status:           types.GetCompositeScheduleStatusRejected,
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.Status())
	fmt.Println("chargingSchedule:", conf.ChargingSchedule())
	// Output:
	// status: Rejected
	// chargingSchedule: <nil>
}

// ExampleNewConf_zeroValueSchedule shows that NewConf rejects a
// ChargingSchedule that [types.NewChargingSchedule] did not build. The Field
// of each error is the path of the field in the message.
func ExampleNewConf_zeroValueSchedule() {
	schedule := types.ChargingSchedule{}

	_, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
		Status:           types.GetCompositeScheduleStatusAccepted,
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: &schedule,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field)
	}
	// Output:
	// chargingSchedule.chargingRateUnit
	// chargingSchedule.chargingSchedulePeriod
}
