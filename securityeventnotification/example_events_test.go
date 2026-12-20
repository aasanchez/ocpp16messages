//go:build !functional && !integration

package securityeventnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleEventFirmwareUpdated reports a known security event of section 8.
func ExampleEventFirmwareUpdated() {
	timestamp, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	msg, err := securityeventnotification.NewReq(
		securityeventnotification.ReqFields{
			Type:      securityeventnotification.EventFirmwareUpdated,
			Timestamp: timestamp,
			TechInfo:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("type:", msg.Type())
	// Output:
	// type: FirmwareUpdated
}
