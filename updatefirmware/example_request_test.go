package updatefirmware_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/updatefirmware"
)

const (
	exampleLocationValue     = "https://example.com/firmware/v1.2.3.bin"
	exampleRetrieveDateValue = "2025-01-15T10:00:00Z"
	exampleRetriesValue      = 3
	exampleRetryIntValue     = 60
	exampleNegativeValue     = -1

	outLocationLabel = "Location:"
)

// ExampleReq demonstrates creating an UpdateFirmware.req message
// with required fields only.
func ExampleReq() {
	req, err := updatefirmware.Req(updatefirmware.ReqInput{
		Location:      exampleLocationValue,
		RetrieveDate:  exampleRetrieveDateValue,
		Retries:       nil,
		RetryInterval: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(outLocationLabel, req.Location.Value())
	// Output:
	// Location: https://example.com/firmware/v1.2.3.bin
}

// ExampleReq_withRetries demonstrates creating an UpdateFirmware.req message
// with the optional Retries field.
func ExampleReq_withRetries() {
	retries := exampleRetriesValue

	req, err := updatefirmware.Req(updatefirmware.ReqInput{
		Location:      exampleLocationValue,
		RetrieveDate:  exampleRetrieveDateValue,
		Retries:       &retries,
		RetryInterval: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(outLocationLabel, req.Location.Value())
	fmt.Println("Retries:", req.Retries.Value())
	// Output:
	// Location: https://example.com/firmware/v1.2.3.bin
	// Retries: 3
}

// ExampleReq_withAllFields demonstrates creating an UpdateFirmware.req message
// with all optional fields.
func ExampleReq_withAllFields() {
	retries := exampleRetriesValue
	retryInterval := exampleRetryIntValue

	req, err := updatefirmware.Req(updatefirmware.ReqInput{
		Location:      exampleLocationValue,
		RetrieveDate:  exampleRetrieveDateValue,
		Retries:       &retries,
		RetryInterval: &retryInterval,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(outLocationLabel, req.Location.Value())
	fmt.Println("Retries:", req.Retries.Value())
	fmt.Println("RetryInterval:", req.RetryInterval.Value())
	// Output:
	// Location: https://example.com/firmware/v1.2.3.bin
	// Retries: 3
	// RetryInterval: 60
}
