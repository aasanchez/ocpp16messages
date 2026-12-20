//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reservenow"
)

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
)

func BenchmarkReserveNowReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	parentIdTag := testutil.IdToken("PARENT-1")
	fields := reservenow.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		ExpiryDate:    testutil.DateTime(sampleTimestamp),
		IdTag:         testutil.IdToken("TAG-1"),
		ParentIdTag:   &parentIdTag,
		ReservationId: testutil.Integer(sampleId),
	}

	for b.Loop() {
		_, err := reservenow.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
