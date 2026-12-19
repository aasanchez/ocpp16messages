package signedfirmwarestatusnotification_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/signedfirmwarestatusnotification"
)

// ExampleNewConf builds a SignedFirmwareStatusNotification.conf message. It has
// no fields.
func ExampleNewConf() {
	msg := signedfirmwarestatusnotification.NewConf()

	fmt.Printf("%+v\n", msg)
	// Output:
	// {}
}
