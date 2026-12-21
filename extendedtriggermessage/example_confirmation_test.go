//go:build !functional && !integration

package extendedtriggermessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a ExtendedTriggerMessage.conf message (Security
// Whitepaper section 5.6) with its required fields.
func ExampleNewConf() {
	msg, err := extendedtriggermessage.NewConf(
		extendedtriggermessage.ConfFields{
			Status: types.TriggerMessageStatusEnumTypeAccepted,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
