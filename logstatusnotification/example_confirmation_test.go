//go:build !functional && !integration

package logstatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/logstatusnotification"
)

// ExampleNewConf builds a LogStatusNotification.conf message. It has no fields.
func ExampleNewConf() {
	msg := logstatusnotification.NewConf()

	fmt.Printf("%+v\n", msg)
	// Output:
	// {}
}
