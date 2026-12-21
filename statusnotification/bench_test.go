//go:build !functional && !integration

package statusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

func BenchmarkStatusNotificationReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	info := testutil.CiString50("info")
	timestamp := testutil.DateTime(sampleTimestamp)
	vendorId := testutil.CiString255("vendor")
	vendorErrorCode := testutil.CiString50("E1")
	fields := statusnotification.ReqFields{
		ConnectorId:     testutil.Integer(sampleId),
		ErrorCode:       types.ChargePointErrorCodeOtherError,
		Info:            &info,
		Status:          types.ChargePointStatusFaulted,
		Timestamp:       &timestamp,
		VendorId:        &vendorId,
		VendorErrorCode: &vendorErrorCode,
	}

	for b.Loop() {
		_, err := statusnotification.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
)
