//go:build !functional && !integration

package statusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/statusnotification"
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

func FuzzStatusNotificationReq(f *testing.F) {
	f.Add(seedZero, "NoError", "Available")
	f.Add(seedNegative, "NoError", "Available")
	f.Add(seedOne, "", "Charging")
	f.Add(seedOne, "OtherError", "charging")

	f.Fuzz(func(t *testing.T, connectorId int, errorCode, status string) {
		_, err := statusnotification.NewReq(statusnotification.ReqFields{
			ConnectorId:     integerOrSkip(t, connectorId),
			ErrorCode:       types.ChargePointErrorCode(errorCode),
			Info:            nil,
			Status:          types.ChargePointStatus(status),
			Timestamp:       nil,
			VendorId:        nil,
			VendorErrorCode: nil,
		})

		valid := connectorId >= minConnectorId &&
			types.ChargePointErrorCode(errorCode).IsValid() &&
			types.ChargePointStatus(status).IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"(%d, %q, %q): error = %v",
				connectorId, errorCode, status, err,
			)
		}
	})
}
