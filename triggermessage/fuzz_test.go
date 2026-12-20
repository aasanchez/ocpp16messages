//go:build !functional && !integration

package triggermessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/triggermessage"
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

func FuzzTriggerMessageReq(f *testing.F) {
	f.Add("Heartbeat", seedOne)
	f.Add("", seedZero)
	f.Add("heartbeat", seedNegative)

	f.Fuzz(func(t *testing.T, requestedMessage string, connectorId int) {
		integer := integerOrSkip(t, connectorId)

		_, err := triggermessage.NewReq(triggermessage.ReqFields{
			RequestedMessage: types.MessageTrigger(requestedMessage),
			ConnectorId:      &integer,
		})

		valid := connectorId > minConnectorId &&
			types.MessageTrigger(requestedMessage).IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"requestedMessage %q, connectorId %d: error = %v",
				requestedMessage, connectorId, err,
			)
		}
	})
}

// FuzzTriggerMessageConf fuzzes status of TriggerMessage.conf: the
// constructor accepts exactly the values of TriggerMessageStatus.
func FuzzTriggerMessageConf(f *testing.F) {
	f.Add(string(types.TriggerMessageStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := triggermessage.NewConf(triggermessage.ConfFields{
			Status: types.TriggerMessageStatus(value),
		})

		valid := types.TriggerMessageStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
