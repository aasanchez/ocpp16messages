//go:build !functional && !integration

package getdiagnostics_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	types "github.com/evcorehq/ocpp16types"
)

const exampleRetries = 3

// ExampleNewReq builds a GetDiagnostics.req message. location is an anyURI
// (section 6.25), held as text. The optional fields are pointers; nil leaves
// them out.
func ExampleNewReq() {
	retries, err := types.NewInteger(exampleRetries)
	if err != nil {
		fmt.Println(err)

		return
	}

	startTime, err := types.NewDateTime("2025-01-01T00:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := getdiagnostics.NewReq(getdiagnostics.ReqFields{
		Location:      testLocation,
		Retries:       &retries,
		RetryInterval: nil,
		StartTime:     &startTime,
		StopTime:      nil,
	})

	fmt.Println("location:", req.Location())
	fmt.Println("retries:", *req.Retries())
	fmt.Println("startTime:", *req.StartTime())
	fmt.Println("stopTime:", req.StopTime())
	// Output:
	// location: ftp://example.com/diagnostics/
	// retries: 3
	// startTime: 2025-01-01T00:00:00Z
	// stopTime: <nil>
}
