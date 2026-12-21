//go:build !functional && !integration

package clearchargingprofile_test

import (
	"testing"

	ccp "github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// Sample wire values that the benchmarks share.
const (
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
	// sampleStackLevel is the lowest stackLevel.
	sampleStackLevel = 0
)

func BenchmarkClearChargingProfileReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	id := testutil.Integer(sampleId)
	connectorId := testutil.Integer(sampleId)
	purpose := types.ChargingProfilePurposeTypeTxProfile
	stackLevel := testutil.Integer(sampleStackLevel)
	fields := ccp.ReqFields{
		Id:                     &id,
		ConnectorId:            &connectorId,
		ChargingProfilePurpose: &purpose,
		StackLevel:             &stackLevel,
	}

	for b.Loop() {
		_, err := ccp.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
