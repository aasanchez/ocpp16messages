//go:build !functional && !integration

package triggermessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// Sample wire values that the benchmarks share.
const (
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
)

func BenchmarkTriggerMessageReq(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(sampleId)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerStatusNotification,
		ConnectorId:      &connectorId,
	}

	for b.Loop() {
		_, err := triggermessage.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
