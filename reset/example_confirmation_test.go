//go:build !functional && !integration

package reset_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/reset"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a Reset.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := reset.NewConf(reset.ConfFields{
		Status: types.ResetStatusAccepted,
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
// value of ResetStatus. Use [types.ParseResetStatus] to turn text into a
// ResetStatus.
func ExampleNewConf_invalidStatus() {
	_, err := reset.NewConf(reset.ConfFields{
		Status: unknown,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.41
}
