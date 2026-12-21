//go:build !functional && !integration

package signedupdatefirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// exampleRequestId is the requestId of the examples.
	exampleRequestId = 42
)

// ExampleNewReq builds a SignedUpdateFirmware.req message (Security Whitepaper
// section 5.21) with its required fields.
func ExampleNewReq() {
	requestId, err := types.NewInteger(exampleRequestId)
	if err != nil {
		fmt.Println(err)

		return
	}

	retrieve, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	firmware, err := types.NewFirmwareType(types.FirmwareTypeFields{
		Location:           "https://example.com/firmware.bin",
		RetrieveDateTime:   retrieve,
		InstallDateTime:    nil,
		SigningCertificate: "-----BEGIN CERTIFICATE-----",
		Signature:          "c2lnbmF0dXJl",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	msg := signedupdatefirmware.NewReq(signedupdatefirmware.ReqFields{
		Retries:       nil,
		RetryInterval: nil,
		RequestId:     requestId,
		Firmware:      firmware,
	})

	fmt.Println("requestId:", msg.RequestId())
	fmt.Println("firmware:", msg.Firmware())
	// Output:
	// requestId: 42
	// firmware: FirmwareType{location: https://example.com/firmware.bin, retrieveDateTime: 2025-01-02T15:00:00Z, signingCertificate: 27 chars, signature: 12 chars}
}
