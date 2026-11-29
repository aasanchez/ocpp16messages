package starttransaction_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/starttransaction"
	types "github.com/aasanchez/ocpp16types"
)

const (
	testValidIdTag        = "RFID-TAG-12345"
	testValidTimestamp    = "2025-01-15T10:30:00Z"
	testConnectorIdOne    = 1
	testMeterStart1000    = 1000
	testReservationId42   = 42
	testValueZero         = 0
	testValueNegativeOne  = -1
	errFieldConnectorId   = "connectorId"
	errFieldMeterStart    = "meterStart"
	errFieldTimestamp     = "timestamp"
	errFieldReservationId = "reservationId"
)

func TestReq_Valid(t *testing.T) {
	t.Parallel()

	req, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != testConnectorIdOne {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testConnectorIdOne,
			req.ConnectorId.Value(),
		)
	}

	if req.IdTag.String() != testValidIdTag {
		t.Errorf(testutil.ErrorMismatch, testValidIdTag, req.IdTag.String())
	}

	if req.MeterStart.Value() != testMeterStart1000 {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testMeterStart1000,
			req.MeterStart.Value(),
		)
	}
}

func TestReq_ValidWithReservation(t *testing.T) {
	t.Parallel()

	reservationId := testReservationId42

	req, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: &reservationId,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ReservationId == nil {
		t.Error("Req() ReservationId = nil, want non-nil")
	}

	expectedReservationId := int32(testReservationId42)
	if req.ReservationId.Value() != expectedReservationId {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedReservationId,
			req.ReservationId.Value(),
		)
	}
}

// Section 6.45: "integer connectorId > 0".
func TestReq_ConnectorIdZero(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testValueZero,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf(testutil.ErrorWrapping, err, types.ErrInvalidValue)
	}
}

func TestReq_ConnectorIdNegative(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testValueNegativeOne,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for negative connectorId")
	}

	if !strings.Contains(err.Error(), errFieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldConnectorId)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyIdTagAccepted(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         "",
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_IdTagTooLong(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         "RFID-ABC123456789012345", // 23 chars, max is 20
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for IdTag too long")
	}

	if !strings.Contains(err.Error(), "maximum length of") {
		t.Errorf(
			"Req() error = %v, want 'maximum length of'",
			err,
		)
	}
}

func TestReq_IdTagInvalidCharacters(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         "RFID\x00ABC",
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for non-printable chars")
	}

	if !strings.Contains(err.Error(), "only printable ASCII allowed") {
		t.Errorf(
			"Req() error = %v, want 'only printable ASCII allowed'",
			err,
		)
	}
}

func TestReq_MeterStartZero(t *testing.T) {
	t.Parallel()

	req, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testValueZero,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.MeterStart.Value() != testValueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testValueZero,
			req.MeterStart.Value(),
		)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_MeterStartNegativeAccepted(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testValueNegativeOne,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_InvalidTimestamp(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     "not-a-timestamp",
		ReservationId: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for invalid timestamp")
	}

	if !strings.Contains(err.Error(), errFieldTimestamp) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTimestamp)
	}
}

func TestReq_EmptyTimestamp(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     "",
		ReservationId: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for empty timestamp")
	}

	if !strings.Contains(err.Error(), errFieldTimestamp) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTimestamp)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_ReservationIdNegativeAccepted(t *testing.T) {
	t.Parallel()

	reservationId := testValueNegativeOne

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testConnectorIdOne,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: &reservationId,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_MultipleErrors(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testValueNegativeOne,
		IdTag:         testutil.NonPrintable,
		MeterStart:    testutil.Int32Overflow,
		Timestamp:     "invalid",
		ReservationId: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for multiple invalid fields")
	}

	errStr := err.Error()

	if !strings.Contains(errStr, errFieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldConnectorId)
	}

	if !strings.Contains(errStr, "idTag") {
		t.Errorf(testutil.ErrorWantContains, err, "idTag")
	}

	if !strings.Contains(errStr, errFieldMeterStart) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldMeterStart)
	}

	if !strings.Contains(errStr, errFieldTimestamp) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTimestamp)
	}
}

func TestReq_MultipleErrorsWithReservation(t *testing.T) {
	t.Parallel()

	reservationId := testutil.Int32Overflow

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testValueNegativeOne,
		IdTag:         testutil.NonPrintable,
		MeterStart:    testutil.Int32Overflow,
		Timestamp:     "invalid",
		ReservationId: &reservationId,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for multiple invalid fields")
	}

	errStr := err.Error()

	if !strings.Contains(errStr, errFieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldConnectorId)
	}

	if !strings.Contains(errStr, errFieldReservationId) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldReservationId)
	}
}

func TestReq_ConnectorIdOutOfRange(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.Req(starttransaction.ReqInput{
		ConnectorId:   testutil.Int32Overflow,
		IdTag:         testValidIdTag,
		MeterStart:    testMeterStart1000,
		Timestamp:     testValidTimestamp,
		ReservationId: nil,
	})
	if !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf(testutil.ErrorWrapping, err, types.ErrInvalidValue)
	}

	if !strings.Contains(err.Error(), errFieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldConnectorId)
	}
}
