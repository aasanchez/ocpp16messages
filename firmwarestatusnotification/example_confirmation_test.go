//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"fmt"

	fsn "github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
)

// ExampleNewConf builds a FirmwareStatusNotification.conf message. It has no
// fields.
func ExampleNewConf() {
	conf := fsn.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
