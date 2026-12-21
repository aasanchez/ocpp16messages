//go:build !functional && !integration

package reservenow_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/reservenow"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a ReserveNow.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := reservenow.NewConf(reservenow.ConfFields{
		Status: types.ReservationStatusAccepted,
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
// value of ReservationStatus. Use [types.ParseReservationStatus] to turn text
// into a ReservationStatus.
func ExampleNewConf_invalidStatus() {
	_, err := reservenow.NewConf(reservenow.ConfFields{
		Status: "Invalid",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.40
}
