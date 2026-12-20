//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a GetInstalledCertificateIds.conf message (Security
// Whitepaper section 5.8) with its required fields.
func ExampleNewConf() {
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

	status := types.GetInstalledCertificateStatusEnumTypeAccepted

	msg, err := getinstalledcertificateids.NewConf(
		getinstalledcertificateids.ConfFields{
			Status:              status,
			CertificateHashData: []types.CertificateHashDataType{hashData},
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	fmt.Println("certificateHashData:", len(msg.CertificateHashData()), "item")
	// Output:
	// status: Accepted
	// certificateHashData: 1 item
}
