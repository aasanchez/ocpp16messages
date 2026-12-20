//go:build !functional && !integration

package datatransfer_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/datatransfer"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a DataTransfer.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := datatransfer.NewConf(datatransfer.ConfFields{
		Status: types.DataTransferStatusAccepted,
		Data:   nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.Status())
	fmt.Println("data:", conf.Data())
	// Output:
	// status: Accepted
	// data: <nil>
}

// ExampleNewConf_invalidStatus shows the error for a status that is not a
// value of DataTransferStatus. Use [types.ParseDataTransferStatus] to turn
// text into a status.
func ExampleNewConf_invalidStatus() {
	_, err := datatransfer.NewConf(datatransfer.ConfFields{
		Status: "Unknown",
		Data:   nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.23
}
