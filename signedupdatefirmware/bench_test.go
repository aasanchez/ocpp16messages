//go:build !functional && !integration

package signedupdatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	suf "github.com/evcorehq/ocpp16messages/signedupdatefirmware"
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

func BenchmarkSignedUpdateFirmwareReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
	fields := suf.ReqFields{
		Retries:       &retries,
		RetryInterval: &retryInterval,
		RequestId:     testutil.Integer(sampleId),
		Firmware:      testutil.Firmware(),
	}

	for b.Loop() {
		_ = suf.NewReq(fields)
	}
}
