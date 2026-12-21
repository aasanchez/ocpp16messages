//go:build !functional && !integration

package signcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/signcertificate"
)

// ExampleNewReq builds a SignCertificate.req message (Security Whitepaper
// section 5.17) with its required fields.
func ExampleNewReq() {
	msg, err := signcertificate.NewReq(signcertificate.ReqFields{
		Csr: "-----BEGIN CERTIFICATE REQUEST-----",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("csr:", msg.Csr())
	// Output:
	// csr: -----BEGIN CERTIFICATE REQUEST-----
}
