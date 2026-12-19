package deletecertificate_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/deletecertificate"
	types "github.com/aasanchez/ocpp16types"
)

// ExampleNewConf builds a DeleteCertificate.conf message (Security Whitepaper
// section 5.4) with its required fields.
func ExampleNewConf() {
	msg, err := deletecertificate.NewConf(deletecertificate.ConfFields{
		Status: types.DeleteCertificateStatusEnumTypeAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Accepted
}
