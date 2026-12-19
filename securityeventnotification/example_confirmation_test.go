package securityeventnotification_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/securityeventnotification"
)

// ExampleNewConf builds a SecurityEventNotification.conf message. It has no
// fields.
func ExampleNewConf() {
	msg := securityeventnotification.NewConf()

	fmt.Printf("%+v\n", msg)
	// Output:
	// {}
}
