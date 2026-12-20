//go:build !functional && !integration

package remotestoptransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a RemoteStopTransaction.conf message with status
// Accepted.
func ExampleNewConf() {
	conf, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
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
	_, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
		Status: "Unknown",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.39
}
