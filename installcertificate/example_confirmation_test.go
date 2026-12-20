//go:build !functional && !integration

package installcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/installcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a InstallCertificate.conf message (Security Whitepaper
// section 5.12) with its required fields.
func ExampleNewConf() {
	msg, err := installcertificate.NewConf(installcertificate.ConfFields{
		Status: types.CertificateStatusEnumTypeAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
