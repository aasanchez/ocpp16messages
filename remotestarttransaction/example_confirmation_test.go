//go:build !functional && !integration

package remotestarttransaction_test

import (
	"fmt"

	rst "github.com/evcorehq/ocpp16messages/remotestarttransaction"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a RemoteStartTransaction.conf message with status
// Accepted.
func ExampleNewConf() {
	conf, err := rst.NewConf(rst.ConfFields{
		Status: types.RemoteStartStopStatusAccepted,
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
// value of RemoteStartStopStatus. Use [types.ParseRemoteStartStopStatus] to
// turn text into a RemoteStartStopStatus.
func ExampleNewConf_invalidStatus() {
	_, err := rst.NewConf(rst.ConfFields{
		Status: "Unknown",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.39
}
