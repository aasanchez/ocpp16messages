//go:build !functional && !integration

package datatransfer_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/datatransfer"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a DataTransfer.req message with a vendorId, a
// messageId and data. Build the CiString fields with the constructors of
// ocpp16types.
func ExampleNewReq() {
	vendorId, err := types.NewCiString255Type("com.example.vendor")
	if err != nil {
		fmt.Println(err)

		return
	}

	messageId, err := types.NewCiString50Type("GetConfig")
	if err != nil {
		fmt.Println(err)

		return
	}

	data := `{"key":"value"}`

	req := datatransfer.NewReq(datatransfer.ReqFields{
		VendorId:  vendorId,
		MessageId: &messageId,
		Data:      &data,
	})

	fmt.Println("vendorId:", req.VendorId())
	fmt.Println("messageId:", req.MessageId())
	fmt.Println("data:", *req.Data())
	// Output:
	// vendorId: com.example.vendor
	// messageId: GetConfig
	// data: {"key":"value"}
}
