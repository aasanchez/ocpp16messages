//go:build !functional && !integration

package updatefirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// ExampleNewConf builds an UpdateFirmware.conf message. It has no fields.
func ExampleNewConf() {
	conf := updatefirmware.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
