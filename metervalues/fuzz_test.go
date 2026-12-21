//go:build !functional && !integration

package metervalues_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/metervalues"
	types "github.com/evcorehq/ocpp16types"
)

const (
	fuzzTimestamp = "2025-01-02T15:00:00Z"
	// seedZero and seedOne are seed values of the integer arguments.
	seedNegative = -1
	seedZero     = 0
	seedOne      = 1
	// minConnectorId is connectorId 0: the whole Charge Point (section 6).
	minConnectorId = 0
)

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

func FuzzMeterValuesReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		_, err := metervalues.NewReq(metervalues.ReqFields{
			ConnectorId:   integerOrSkip(t, connectorId),
			TransactionId: nil,
			MeterValue: []types.MeterValue{
				testutil.SimpleMeterValue(fuzzTimestamp, "1"),
			},
		})

		if (err == nil) != (connectorId >= minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
}
