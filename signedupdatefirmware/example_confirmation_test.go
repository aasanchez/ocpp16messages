//go:build !functional && !integration

package signedupdatefirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a SignedUpdateFirmware.conf message (Security
// Whitepaper section 5.22) with its required fields.
func ExampleNewConf() {
	msg, err := signedupdatefirmware.NewConf(signedupdatefirmware.ConfFields{
		Status: types.UpdateFirmwareStatusEnumTypeAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
