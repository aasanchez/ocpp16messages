//go:build !functional && !integration

package triggermessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a TriggerMessage.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := triggermessage.NewConf(triggermessage.ConfFields{
		Status: types.TriggerMessageStatusAccepted,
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
// value of TriggerMessageStatus. Use [types.ParseTriggerMessageStatus] to turn
// text into a TriggerMessageStatus.
func ExampleNewConf_invalidStatus() {
	_, err := triggermessage.NewConf(triggermessage.ConfFields{
		Status: invalid,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.44
}
