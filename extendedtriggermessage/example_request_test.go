//go:build !functional && !integration

package extendedtriggermessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a ExtendedTriggerMessage.req message (Security
// Whitepaper section 5.5) with its required fields.
func ExampleNewReq() {
	msg, err := extendedtriggermessage.NewReq(extendedtriggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerEnumTypeBootNotification,
		ConnectorId:      nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestedMessage:", msg.RequestedMessage())
	// Output:
	// requestedMessage: BootNotification
}
