package authorize_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/authorize"
	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

const testValidIdTag = "RFID-TAG-12345"

func TestReq_Valid(t *testing.T) {
	t.Parallel()

	req, err := authorize.Req(authorize.ReqInput{IdTag: testValidIdTag})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.IdTag.String() != testValidIdTag {
		t.Errorf(testutil.ErrorMismatch, testValidIdTag, req.IdTag.String())
	}
}

func TestReq_EmptyIdTag(t *testing.T) {
	t.Parallel()

	_, err := authorize.Req(authorize.ReqInput{IdTag: ""})
	if err == nil {
		t.Error("Req() error = nil, want error for empty idTag")
	}

	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf(testutil.ErrorWrapping, err, types.ErrEmptyValue)
	}
}

func TestReq_IdTagTooLong(t *testing.T) {
	t.Parallel()

	// 23 chars, max is 20
	_, err := authorize.Req(authorize.ReqInput{
		IdTag: "RFID-ABC123456789012345",
	})
	if err == nil {
		t.Error("Req() error = nil, want error for IdTag too long")
	}

	if !strings.Contains(err.Error(), "exceeds maximum length") {
		t.Errorf(
			"Req() error = %v, want 'exceeds maximum length'",
			err,
		)
	}
}

func TestReq_InvalidCharacters(t *testing.T) {
	t.Parallel()

	// Contains null byte
	_, err := authorize.Req(authorize.ReqInput{IdTag: "RFID\x00ABC"})
	if err == nil {
		t.Error(
			"Req() error = nil, want error for non-printable chars",
		)
	}

	if !strings.Contains(err.Error(), "non-printable ASCII") {
		t.Errorf(
			"Req() error = %v, want 'non-printable ASCII'",
			err,
		)
	}
}
