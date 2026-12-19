package signedfirmwarestatusnotification_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/signedfirmwarestatusnotification"
	types "github.com/aasanchez/ocpp16types"
)

// ExampleNewReq builds a SignedFirmwareStatusNotification.req message (Security
// Whitepaper section 5.19) with its required fields.
func ExampleNewReq() {
	msg, err := signedfirmwarestatusnotification.NewReq(
		signedfirmwarestatusnotification.ReqFields{
			Status:    types.FirmwareStatusEnumTypeDownloaded,
			RequestId: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", msg.Status())
	// Output:
	// status: Downloaded
}
