//go:build !functional && !integration

package sendlocallist_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a SendLocalList.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := sendlocallist.NewConf(sendlocallist.ConfFields{
		Status: types.UpdateStatusAccepted,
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
// value of UpdateStatus. Use [types.ParseUpdateStatus] to turn text into an
// UpdateStatus.
func ExampleNewConf_invalidStatus() {
	_, err := sendlocallist.NewConf(sendlocallist.ConfFields{
		Status: "Invalid",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.47
}
