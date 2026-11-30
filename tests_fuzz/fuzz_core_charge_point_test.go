//go:build fuzz

package fuzz

import (
	"errors"
	"testing"

	"github.com/aasanchez/ocpp16messages/bootnotification"
	"github.com/aasanchez/ocpp16messages/datatransfer"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/metervalues"
	"github.com/aasanchez/ocpp16messages/starttransaction"
	"github.com/aasanchez/ocpp16messages/statusnotification"
	"github.com/aasanchez/ocpp16messages/stoptransaction"
	types "github.com/aasanchez/ocpp16types"
)

// The targets below fuzz the rules that the messages add: the chapter 6
// connectorId rules and the enumeration fields. The rules of the field types
// are fuzzed in ocpp16types.

const (
	fuzzTimestamp = "2025-01-02T15:00:00Z"

	// seedZero and seedOne are seed values of the integer arguments.
	seedNegative = -1
	seedZero     = 0
	seedOne      = 1
	// minConnectorId is connectorId 0: the whole Charge Point (section 6).
	minConnectorId = 0
	// noListVersion and emptyListVersion are the listVersion values that
	// SendLocalList.req cannot carry (errata v4.0 item 3.52).
	noListVersion    = -1
	emptyListVersion = 0
	// firstEntry and secondEntry index the two list entries of a target.
	firstEntry  = 0
	secondEntry = 1
)

// wantEnumErr fails the test unless err is nil exactly when valid is true,
// and wraps ErrEmptyValue for an empty value and ErrInvalidValue otherwise.
func wantEnumErr(t *testing.T, err error, value string, valid bool) {
	t.Helper()

	switch {
	case valid && err != nil:
		t.Fatalf("value %q: error = %v, want nil", value, err)
	case valid:
	case value == "" && !errors.Is(err, types.ErrEmptyValue):
		t.Fatalf("value %q: error = %v, want ErrEmptyValue", value, err)
	case value != "" && !errors.Is(err, types.ErrInvalidValue):
		t.Fatalf("value %q: error = %v, want ErrInvalidValue", value, err)
	default:
		// err wraps the expected sentinel.
	}
}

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

func FuzzBootNotificationConf(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, status string) {
		conf, err := bootnotification.NewConf(bootnotification.ConfFields{
			CurrentTime: testutil.DateTime(fuzzTimestamp),
			Interval:    types.Integer{},
			Status:      types.RegistrationStatus(status),
		})

		valid := types.RegistrationStatus(status).IsValid()
		wantEnumErr(t, err, status, valid)

		if valid && string(conf.Status()) != status {
			t.Fatalf("Status() = %q, want %q", conf.Status(), status)
		}
	})
}

func FuzzDataTransferConf(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("UnknownVendor")

	f.Fuzz(func(t *testing.T, status string) {
		_, err := datatransfer.NewConf(datatransfer.ConfFields{
			Status: types.DataTransferStatus(status),
			Data:   nil,
		})

		wantEnumErr(t, err, status, types.DataTransferStatus(status).IsValid())
	})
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

func FuzzStartTransactionReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		_, err := starttransaction.NewReq(starttransaction.ReqFields{
			ConnectorId:   integerOrSkip(t, connectorId),
			IdTag:         types.IdToken{},
			MeterStart:    types.Integer{},
			ReservationId: nil,
			Timestamp:     testutil.DateTime(fuzzTimestamp),
		})

		if (err == nil) != (connectorId > minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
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

func FuzzStopTransactionReq(f *testing.F) {
	f.Add(true, "Local")
	f.Add(true, "")
	f.Add(false, "")
	f.Add(true, "local")

	f.Fuzz(func(t *testing.T, hasReason bool, reason string) {
		var reasonPtr *types.Reason

		if hasReason {
			value := types.Reason(reason)
			reasonPtr = &value
		}

		_, err := stoptransaction.NewReq(stoptransaction.ReqFields{
			IdTag:           nil,
			MeterStop:       types.Integer{},
			Timestamp:       testutil.DateTime(fuzzTimestamp),
			TransactionId:   types.Integer{},
			Reason:          reasonPtr,
			TransactionData: nil,
		})

		wantEnumErr(
			t, err, reason, !hasReason || types.Reason(reason).IsValid(),
		)
	})
}
