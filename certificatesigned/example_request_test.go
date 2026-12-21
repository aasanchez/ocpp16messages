//go:build !functional && !integration

package certificatesigned_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
)

// ExampleNewReq builds a CertificateSigned.req message (Security Whitepaper
// section 5.1) with its required fields.
func ExampleNewReq() {
	msg, err := certificatesigned.NewReq(certificatesigned.ReqFields{
		CertificateChain: "-----BEGIN CERTIFICATE-----",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateChain:", msg.CertificateChain())
	// Output:
	// certificateChain: -----BEGIN CERTIFICATE-----
}
