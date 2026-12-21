//go:build !functional && !integration

package updatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleRetries and sampleRetryInterval are retry settings.
	sampleRetries       = 3
	sampleRetryInterval = 60
)

func BenchmarkUpdateFirmwareReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
	fields := updatefirmware.ReqFields{
		Location:      testLocation,
		Retries:       &retries,
		RetrieveDate:  testutil.DateTime(sampleTimestamp),
		RetryInterval: &retryInterval,
	}

	for b.Loop() {
		_ = updatefirmware.NewReq(fields)
	}
}
