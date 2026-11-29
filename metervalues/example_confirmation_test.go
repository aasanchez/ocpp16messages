package metervalues_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/metervalues"
)

// ExampleNewConf builds a MeterValues.conf message. It has no fields.
func ExampleNewConf() {
	conf := metervalues.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
