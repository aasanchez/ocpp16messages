//go:build !functional && !integration

package getlog_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// Sample wire values that the benchmarks share.
const (
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
	// sampleRetries and sampleRetryInterval are retry settings.
	sampleRetries       = 3
	sampleRetryInterval = 60
)

func BenchmarkGetLogReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
	fields := getlog.ReqFields{
		LogType:       types.LogEnumTypeSecurityLog,
		RequestId:     testutil.Integer(sampleId),
		Retries:       &retries,
		RetryInterval: &retryInterval,
		Log:           testutil.LogParameters(),
	}

	for b.Loop() {
		_, err := getlog.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
