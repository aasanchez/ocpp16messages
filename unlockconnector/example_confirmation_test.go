//go:build !functional && !integration

package unlockconnector_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/unlockconnector"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds an UnlockConnector.conf message with status Unlocked.
func ExampleNewConf() {
	conf, err := unlockconnector.NewConf(unlockconnector.ConfFields{
		Status: types.UnlockStatusUnlocked,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.Status())
	// Output:
	// status: Unlocked
}

// ExampleNewConf_invalidStatus shows the error for a status that is not a
// value of UnlockStatus. Use [types.ParseUnlockStatus] to turn text into an
// UnlockStatus.
func ExampleNewConf_invalidStatus() {
	_, err := unlockconnector.NewConf(unlockconnector.ConfFields{
		Status: "Unknown",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.46
}
