//go:build !functional && !integration

package unlockconnector_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	types "github.com/evcorehq/ocpp16types"
)

func FuzzUnlockConnectorReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		_, err := unlockconnector.NewReq(unlockconnector.ReqFields{
			ConnectorId: integerOrSkip(t, connectorId),
		})

		if (err == nil) != (connectorId > minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
}

const (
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

// FuzzUnlockConnectorConf fuzzes status of UnlockConnector.conf: the
// constructor accepts exactly the values of UnlockStatus.
func FuzzUnlockConnectorConf(f *testing.F) {
	f.Add(string(types.UnlockStatusUnlocked))
	f.Add("")
	f.Add("unlocked")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := unlockconnector.NewConf(unlockconnector.ConfFields{
			Status: types.UnlockStatus(value),
		})

		valid := types.UnlockStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
