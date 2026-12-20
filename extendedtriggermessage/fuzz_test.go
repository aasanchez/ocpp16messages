//go:build !functional && !integration

package extendedtriggermessage_test

import (
	"testing"

	etm "github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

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

func FuzzExtendedTriggerMessageReq(f *testing.F) {
	f.Add("Heartbeat", seedOne)
	f.Add("", seedZero)
	f.Add("SignChargePointCertificate", seedNegative)

	f.Fuzz(func(t *testing.T, requestedMessage string, connectorId int) {
		integer := integerOrSkip(t, connectorId)
		trigger := types.MessageTriggerEnumType(requestedMessage)

		_, err := etm.NewReq(etm.ReqFields{
			RequestedMessage: trigger,
			ConnectorId:      &integer,
		})

		valid := connectorId > minConnectorId && trigger.IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"requestedMessage %q, connectorId %d: error = %v",
				requestedMessage, connectorId, err,
			)
		}
	})
}

// FuzzExtendedTriggerMessageConf fuzzes status of ExtendedTriggerMessage.conf:
// the constructor accepts exactly the values of TriggerMessageStatusEnumType.
func FuzzExtendedTriggerMessageConf(f *testing.F) {
	f.Add(string(types.TriggerMessageStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := etm.NewConf(etm.ConfFields{
			Status: types.TriggerMessageStatusEnumType(value),
		})

		valid := types.TriggerMessageStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
