//go:build !functional && !integration

package signcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/signcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a SignCertificate.conf message (Security Whitepaper
// section 5.18) with its required fields.
func ExampleNewConf() {
	msg, err := signcertificate.NewConf(signcertificate.ConfFields{
		Status: types.GenericStatusEnumTypeAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
