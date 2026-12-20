//go:build !functional && !integration

package setchargingprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a SetChargingProfile.conf message with status
// Accepted.
func ExampleNewConf() {
	conf, err := setchargingprofile.NewConf(setchargingprofile.ConfFields{
		Status: types.ChargingProfileStatusAccepted,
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
// value of ChargingProfileStatus. Use [types.ParseChargingProfileStatus] to
// turn text into a ChargingProfileStatus.
func ExampleNewConf_invalidStatus() {
	_, err := setchargingprofile.NewConf(setchargingprofile.ConfFields{
		Status: "Invalid",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.11
}
