//go:build !functional && !integration

package changeavailability_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/changeavailability"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a ChangeAvailability.conf message with status
// Accepted.
func ExampleNewConf() {
	conf, err := changeavailability.NewConf(changeavailability.ConfFields{
		Status: types.AvailabilityStatusAccepted,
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
// value of AvailabilityStatus. Use [types.ParseAvailabilityStatus] to turn
// text into an AvailabilityStatus.
func ExampleNewConf_invalidStatus() {
	_, err := changeavailability.NewConf(changeavailability.ConfFields{
		Status: unknown,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.3
}
