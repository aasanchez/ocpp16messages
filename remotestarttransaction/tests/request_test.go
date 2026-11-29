package remotestarttransaction_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	rst "github.com/aasanchez/ocpp16messages/remotestarttransaction"
	types "github.com/aasanchez/ocpp16types"
)

const (
	testValidIdTag        = "RFID-TAG-12345"
	testConnectorIdOne    = 1
	testConnectorIdZero   = 0
	testConnectorIdMax    = 2147483647
	testConnectorIdOver   = 2147483648
	testConnectorIdNeg    = -1
	errIdTag              = "idTag"
	errConnectorId        = "connectorId"
	errExceedsMaxLength   = "maximum length of"
	errNonPrintableASCII  = "only printable ASCII allowed"
	fieldNameConnectorId  = "ConnectorId"
	wantConnectorIdNilMsg = "ConnectorId should be nil"
)

func TestReq_Valid_IdTagOnly(t *testing.T) {
	t.Parallel()

	req, err := rst.Req(rst.ReqInput{
		IdTag:       testValidIdTag,
		ConnectorId: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.IdTag.Value() != testValidIdTag {
		t.Errorf(testutil.ErrorMismatch, testValidIdTag, req.IdTag.Value())
	}

	if req.ConnectorId != nil {
		t.Errorf(testutil.ErrorWantNonNil, wantConnectorIdNilMsg)
	}
}

func TestReq_Valid_WithConnectorId(t *testing.T) {
	t.Parallel()

	connectorId := testConnectorIdOne

	req, err := rst.Req(rst.ReqInput{
		IdTag:       testValidIdTag,
		ConnectorId: &connectorId,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.IdTag.Value() != testValidIdTag {
		t.Errorf(testutil.ErrorMismatch, testValidIdTag, req.IdTag.Value())
	}

	if req.ConnectorId == nil {
		t.Errorf(testutil.ErrorWantNonNil, fieldNameConnectorId)
	}

	if req.ConnectorId.Value() != int32(testConnectorIdOne) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			int32(testConnectorIdOne),
			req.ConnectorId.Value(),
		)
	}
}

// Section 6.33: "connectorId SHALL be > 0".
func TestReq_Invalid_ConnectorIdZero(t *testing.T) {
	t.Parallel()

	connectorId := testConnectorIdZero

	_, err := rst.Req(rst.ReqInput{
		IdTag:       testValidIdTag,
		ConnectorId: &connectorId,
	})
	if !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf(testutil.ErrorWrapping, err, types.ErrInvalidValue)
	}
}

func TestReq_Valid_ConnectorIdMax(t *testing.T) {
	t.Parallel()

	connectorId := testConnectorIdMax

	req, err := rst.Req(rst.ReqInput{
		IdTag:       testValidIdTag,
		ConnectorId: &connectorId,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId == nil {
		t.Errorf(testutil.ErrorWantNonNil, fieldNameConnectorId)
	}

	if req.ConnectorId.Value() != int32(testConnectorIdMax) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			int32(testConnectorIdMax),
			req.ConnectorId.Value(),
		)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyIdTagAccepted(t *testing.T) {
	t.Parallel()

	_, err := rst.Req(rst.ReqInput{IdTag: "", ConnectorId: nil})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_IdTagTooLong(t *testing.T) {
	t.Parallel()

	// 23 chars, max is 20
	_, err := rst.Req(rst.ReqInput{
		IdTag:       "RFID-ABC123456789012345",
		ConnectorId: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "IdTag too long")
	}

	if !strings.Contains(err.Error(), errExceedsMaxLength) {
		t.Errorf(testutil.ErrorWantContains, err, errExceedsMaxLength)
	}
}

func TestReq_IdTagInvalidCharacters(t *testing.T) {
	t.Parallel()

	// Contains null byte
	_, err := rst.Req(rst.ReqInput{IdTag: "RFID\x00ABC", ConnectorId: nil})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "non-printable chars in idTag")
	}

	if !strings.Contains(err.Error(), errNonPrintableASCII) {
		t.Errorf(testutil.ErrorWantContains, err, errNonPrintableASCII)
	}
}

func TestReq_ConnectorIdNegative(t *testing.T) {
	t.Parallel()

	connectorId := testConnectorIdNeg

	_, err := rst.Req(rst.ReqInput{
		IdTag:       testValidIdTag,
		ConnectorId: &connectorId,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative connectorId")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_ConnectorIdExceedsMax(t *testing.T) {
	t.Parallel()

	connectorId := testConnectorIdOver

	_, err := rst.Req(rst.ReqInput{
		IdTag:       testValidIdTag,
		ConnectorId: &connectorId,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "connectorId exceeds max")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_MultipleErrors_InvalidIdTagAndConnectorId(t *testing.T) {
	t.Parallel()

	connectorId := testConnectorIdNeg

	_, err := rst.Req(rst.ReqInput{
		IdTag:       testutil.NonPrintable,
		ConnectorId: &connectorId,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid idTag and connectorId")
	}

	// Should contain both errors
	if !strings.Contains(err.Error(), errIdTag) {
		t.Errorf(testutil.ErrorWantContains, err, errIdTag)
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}
