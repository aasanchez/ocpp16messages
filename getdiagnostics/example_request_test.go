package getdiagnostics_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/getdiagnostics"
)

const (
	exampleLocationValue  = "https://example.com/diagnostics"
	exampleRetriesValue   = 3
	exampleRetryIntValue  = 60
	exampleStartTimeValue = "2025-01-01T00:00:00Z"
	exampleStopTimeValue  = "2025-01-02T00:00:00Z"
	exampleNegativeValue  = -1

	outLocationLabel = "Location:"
)

// ExampleReq demonstrates creating a GetDiagnostics.req message
// with required fields only.
func ExampleReq() {
	req, err := getdiagnostics.Req(getdiagnostics.ReqInput{
		Location:      exampleLocationValue,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(outLocationLabel, req.Location.Value())
	// Output:
	// Location: https://example.com/diagnostics
}

// ExampleReq_withRetries demonstrates creating a GetDiagnostics.req message
// with the optional Retries field.
func ExampleReq_withRetries() {
	retries := exampleRetriesValue

	req, err := getdiagnostics.Req(getdiagnostics.ReqInput{
		Location:      exampleLocationValue,
		Retries:       &retries,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(outLocationLabel, req.Location.Value())
	fmt.Println("Retries:", req.Retries.Value())
	// Output:
	// Location: https://example.com/diagnostics
	// Retries: 3
}

// ExampleReq_withAllFields demonstrates creating a GetDiagnostics.req message
// with all optional fields.
func ExampleReq_withAllFields() {
	retries := exampleRetriesValue
	retryInterval := exampleRetryIntValue
	startTime := exampleStartTimeValue
	stopTime := exampleStopTimeValue

	req, err := getdiagnostics.Req(getdiagnostics.ReqInput{
		Location:      exampleLocationValue,
		Retries:       &retries,
		RetryInterval: &retryInterval,
		StartTime:     &startTime,
		StopTime:      &stopTime,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(outLocationLabel, req.Location.Value())
	fmt.Println("Retries:", req.Retries.Value())
	fmt.Println("RetryInterval:", req.RetryInterval.Value())
	// Output:
	// Location: https://example.com/diagnostics
	// Retries: 3
	// RetryInterval: 60
}
