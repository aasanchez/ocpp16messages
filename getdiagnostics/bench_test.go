//go:build !functional && !integration

package getdiagnostics_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleRetries and sampleRetryInterval are retry settings.
	sampleRetries       = 3
	sampleRetryInterval = 60
)

func BenchmarkGetDiagnosticsReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
	startTime := testutil.DateTime(sampleTimestamp)
	stopTime := testutil.DateTime("2025-01-02T16:00:00Z")
	fields := getdiagnostics.ReqFields{
		Location:      testLocation,
		Retries:       &retries,
		RetryInterval: &retryInterval,
		StartTime:     &startTime,
		StopTime:      &stopTime,
	}

	for b.Loop() {
		_ = getdiagnostics.NewReq(fields)
	}
}
