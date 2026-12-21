//go:build !functional && !integration

package certificatesigned_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a CertificateSigned.conf message (Security Whitepaper
// section 5.2) with its required fields.
func ExampleNewConf() {
	msg, err := certificatesigned.NewConf(certificatesigned.ConfFields{
		Status: types.CertificateSignedStatusEnumTypeAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
