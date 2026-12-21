//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reservenow"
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

func FuzzReserveNowReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		_, err := reservenow.NewReq(reservenow.ReqFields{
			ConnectorId:   integerOrSkip(t, connectorId),
			ExpiryDate:    testutil.DateTime(fuzzTimestamp),
			IdTag:         types.IdToken{},
			ParentIdTag:   nil,
			ReservationId: types.Integer{},
		})

		if (err == nil) != (connectorId >= minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
}

// FuzzReserveNowConf fuzzes status of ReserveNow.conf: the
// constructor accepts exactly the values of ReservationStatus.
func FuzzReserveNowConf(f *testing.F) {
	f.Add(string(types.ReservationStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := reservenow.NewConf(reservenow.ConfFields{
			Status: types.ReservationStatus(value),
		})

		valid := types.ReservationStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
