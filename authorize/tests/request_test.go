package authorize_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/authorize"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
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

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyIdTagAccepted(t *testing.T) {
	t.Parallel()

	_, err := authorize.Req(authorize.ReqInput{IdTag: ""})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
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

	if !strings.Contains(err.Error(), "maximum length of") {
		t.Errorf(
			"Req() error = %v, want 'maximum length of'",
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

	if !strings.Contains(err.Error(), "only printable ASCII allowed") {
		t.Errorf(
			"Req() error = %v, want 'only printable ASCII allowed'",
			err,
		)
	}
}
