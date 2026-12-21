//go:build !functional && !integration

package signedfirmwarestatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
)

// ExampleNewConf builds a SignedFirmwareStatusNotification.conf message. It has
// no fields.
func ExampleNewConf() {
	msg := signedfirmwarestatusnotification.NewConf()

	fmt.Printf("%+v\n", msg)
	// Output:
	// {}
}
