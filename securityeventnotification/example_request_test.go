//go:build !functional && !integration

package securityeventnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a SecurityEventNotification.req message (Security
// Whitepaper section 5.15) with its required fields.
func ExampleNewReq() {
	timestamp, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	msg, err := securityeventnotification.NewReq(
		securityeventnotification.ReqFields{
			Type:      "FirmwareUpdated",
			Timestamp: timestamp,
			TechInfo:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("type:", msg.Type())
	fmt.Println("timestamp:", msg.Timestamp())
	// Output:
	// type: FirmwareUpdated
	// timestamp: 2025-01-02T15:00:00Z
}
