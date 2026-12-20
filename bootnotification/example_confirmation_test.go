//go:build !functional && !integration

package bootnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a BootNotification.conf message that accepts the
// Charge Point with a heartbeat interval of 300 seconds.
func ExampleNewConf() {
	currentTime, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	const heartbeatSeconds = 300

	interval, err := types.NewInteger(heartbeatSeconds)
	if err != nil {
		fmt.Println(err)

		return
	}

	conf, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: currentTime,
		Interval:    interval,
		Status:      types.RegistrationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.Status())
	fmt.Println("interval:", conf.Interval())
	// Output:
	// status: Accepted
	// interval: 300
}

// ExampleNewConf_emptyStatus shows the error for a message without status.
func ExampleNewConf_emptyStatus() {
	_, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: types.DateTime{},
		Interval:    types.Integer{},
		Status:      "",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Rule)
	}
	// Output:
	// status Required
}
