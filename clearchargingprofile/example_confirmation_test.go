//go:build !functional && !integration

package clearchargingprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a ClearChargingProfile.conf message with status
// Accepted.
func ExampleNewConf() {
	conf, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: types.ClearChargingProfileStatusAccepted,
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
// value of ClearChargingProfileStatus. Use
// [types.ParseClearChargingProfileStatus] to turn text into a
// ClearChargingProfileStatus.
func ExampleNewConf_invalidStatus() {
	_, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: "Invalid",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.21
}
