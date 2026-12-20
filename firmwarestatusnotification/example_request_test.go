//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"fmt"

	fsn "github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a FirmwareStatusNotification.req message with status
// Installed.
func ExampleNewReq() {
	req, err := fsn.NewReq(fsn.ReqFields{
		Status: types.FirmwareStatusInstalled,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", req.Status())
	// Output:
	// status: Installed
}

// ExampleNewReq_invalidStatus shows the error for a status that is not a value
// of FirmwareStatus. Use [types.ParseFirmwareStatus] to turn text into a
// FirmwareStatus.
func ExampleNewReq_invalidStatus() {
	_, err := fsn.NewReq(fsn.ReqFields{
		Status: "Invalid",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.25
}
