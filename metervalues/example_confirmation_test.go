//go:build !functional && !integration

package metervalues_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/metervalues"
)

// ExampleNewConf builds a MeterValues.conf message. It has no fields.
func ExampleNewConf() {
	conf := metervalues.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
