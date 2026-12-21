//go:build !functional && !integration

package getlog_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getlog"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a GetLog.conf message (Security Whitepaper section
// 5.10) with its required fields.
func ExampleNewConf() {
	msg, err := getlog.NewConf(getlog.ConfFields{
		Status:   types.LogStatusEnumTypeAccepted,
		Filename: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
