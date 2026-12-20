//go:build !functional && !integration

package logstatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a LogStatusNotification.req message (Security Whitepaper
// section 5.13) with its required fields.
func ExampleNewReq() {
	msg, err := logstatusnotification.NewReq(logstatusnotification.ReqFields{
		Status:    types.UploadLogStatusEnumTypeBadMessage,
		RequestId: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: BadMessage
}
