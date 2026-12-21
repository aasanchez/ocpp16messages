//go:build !functional && !integration

package cancelreservation_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/cancelreservation"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a CancelReservation.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: types.CancelReservationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.Status())
	// Output:
	// status: Accepted
}

// ExampleNewConf_invalidStatus shows the error for a status that is not a
// value of CancelReservationStatus. Use [types.ParseCancelReservationStatus]
// to turn text into a CancelReservationStatus.
func ExampleNewConf_invalidStatus() {
	_, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: "Invalid",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.5
}
