//go:build !functional && !integration

package statusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/statusnotification"
)

// ExampleNewConf builds a StatusNotification.conf message. It has no fields.
func ExampleNewConf() {
	conf := statusnotification.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
