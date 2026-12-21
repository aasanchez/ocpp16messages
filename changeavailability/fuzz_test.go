//go:build !functional && !integration

package changeavailability_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func FuzzChangeAvailabilityReq(f *testing.F) {
	f.Add(seedZero, "Operative")
	f.Add(seedNegative, "Inoperative")
	f.Add(seedOne, "")

	f.Fuzz(func(t *testing.T, connectorId int, availabilityType string) {
		_, err := changeavailability.NewReq(changeavailability.ReqFields{
			ConnectorId: integerOrSkip(t, connectorId),
			Type:        types.AvailabilityType(availabilityType),
		})

		valid := connectorId >= minConnectorId &&
			types.AvailabilityType(availabilityType).IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"connectorId %d, type %q: error = %v",
				connectorId, availabilityType, err,
			)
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

// FuzzChangeAvailabilityConf fuzzes status of ChangeAvailability.conf: the
// constructor accepts exactly the values of AvailabilityStatus.
func FuzzChangeAvailabilityConf(f *testing.F) {
	f.Add(string(types.AvailabilityStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := changeavailability.NewConf(changeavailability.ConfFields{
			Status: types.AvailabilityStatus(value),
		})

		valid := types.AvailabilityStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
