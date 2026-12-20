//go:build !functional && !integration

package extendedtriggermessage_test

import (
	"testing"

	etm "github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// Sample wire values that the benchmarks share.
const (
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
)

func BenchmarkExtendedTriggerMessageReq(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(sampleId)
	fields := etm.ReqFields{
		RequestedMessage: types.MessageTriggerEnumTypeStatusNotification,
		ConnectorId:      &connectorId,
	}

	for b.Loop() {
		_, err := etm.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
