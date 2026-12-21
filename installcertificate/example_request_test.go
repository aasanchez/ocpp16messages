//go:build !functional && !integration

package installcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/installcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a InstallCertificate.req message (Security Whitepaper
// section 5.11) with its required fields.
func ExampleNewReq() {
	certificateType := types.CertificateUseEnumTypeCentralSystemRootCertificate

	msg, err := installcertificate.NewReq(installcertificate.ReqFields{
		CertificateType: certificateType,
		Certificate:     "-----BEGIN CERTIFICATE-----",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateType:", msg.CertificateType())
	fmt.Println("certificate:", msg.Certificate())
	// Output:
	// certificateType: CentralSystemRootCertificate
	// certificate: -----BEGIN CERTIFICATE-----
}
