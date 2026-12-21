//go:build !functional && !integration

package updatefirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/updatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds an UpdateFirmware.req message. location is an anyURI
// (section 6.55), held as text. retries and retryInterval are optional; nil
// leaves them out.
func ExampleNewReq() {
	retrieveDate, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := updatefirmware.NewReq(updatefirmware.ReqFields{
		Location:      testLocation,
		Retries:       nil,
		RetrieveDate:  retrieveDate,
		RetryInterval: nil,
	})

	fmt.Println("location:", req.Location())
	fmt.Println("retrieveDate:", req.RetrieveDate())
	// Output:
	// location: https://example.com/firmware.bin
	// retrieveDate: 2025-01-02T15:00:00Z
}
