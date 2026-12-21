//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a GetInstalledCertificateIds.req message (Security
// Whitepaper section 5.7) with its required fields.
func ExampleNewReq() {
	certificateType := types.CertificateUseEnumTypeCentralSystemRootCertificate

	msg, err := getinstalledcertificateids.NewReq(
		getinstalledcertificateids.ReqFields{
			CertificateType: certificateType,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateType:", msg.CertificateType())
	// Output:
	// certificateType: CentralSystemRootCertificate
}
