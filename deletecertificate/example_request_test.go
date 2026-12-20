//go:build !functional && !integration

package deletecertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a DeleteCertificate.req message (Security Whitepaper
// section 5.3) with its required fields.
func ExampleNewReq() {
	serial, err := types.NewCiString40Type("FFF")
	if err != nil {
		fmt.Println(err)

		return
	}

	nameHash, err := types.NewCiString128Type("6A0B1C2D3E4F")
	if err != nil {
		fmt.Println(err)

		return
	}

	keyHash, err := types.NewCiString128Type("0F1E2D3C4B5A")
	if err != nil {
		fmt.Println(err)

		return
	}

	hashData, err := types.NewCertificateHashDataType(
		types.CertificateHashDataTypeFields{
			HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
			IssuerNameHash: nameHash,
			IssuerKeyHash:  keyHash,
			SerialNumber:   serial,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	msg, err := deletecertificate.NewReq(deletecertificate.ReqFields{
		CertificateHashData: hashData,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateHashData:", msg.CertificateHashData())
	// Output:
	// certificateHashData: CertificateHashDataType{hashAlgorithm: SHA256, issuerNameHash: 6A0B1C2D3E4F, issuerKeyHash: 0F1E2D3C4B5A, serialNumber: FFF}
}
