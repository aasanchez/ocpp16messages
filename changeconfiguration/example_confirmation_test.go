//go:build !functional && !integration

package changeconfiguration_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a ChangeConfiguration.conf message with status
// Accepted.
func ExampleNewConf() {
	conf, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
		Status: types.ConfigurationStatusAccepted,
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
// value of ConfigurationStatus. Use [types.ParseConfigurationStatus] to turn
// text into a ConfigurationStatus.
func ExampleNewConf_invalidStatus() {
	_, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
		Status: "Unknown",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.22
}
