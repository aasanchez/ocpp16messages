//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"fmt"

	dsn "github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
)

// ExampleNewConf builds a DiagnosticsStatusNotification.conf message. It has
// no fields.
func ExampleNewConf() {
	conf := dsn.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
