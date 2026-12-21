//go:build !functional && !integration

package signcertificate_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// tooLongCsr is one character more than the maximum length of csr
	// (string[0..5500]).
	tooLongCsr = 5500 + 1
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() signcertificate.ReqFields {
	return signcertificate.ReqFields{
		Csr: "-----BEGIN CERTIFICATE REQUEST-----",
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()

	msg, err := signcertificate.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := msg.Csr(); got != fields.Csr {
		t.Errorf(testutil.ErrorMismatchValue, fields.Csr, got)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Csr = strings.Repeat("A", tooLongCsr)

	_, err := signcertificate.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "csr",
	)
}

// TestNewReq_PEMText checks that csr, PEM text, accepts line breaks but
// no other control character (OCPP 1.6 section 2.2, A00.FR.507).
func TestNewReq_PEMText(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Csr = "-----BEGIN-----\r\nMIIB\n-----END-----\n"

	_, err := signcertificate.NewReq(fields)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	fields.Csr = "-----BEGIN-----\tMIIB"

	_, err = signcertificate.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrInvalidValue, "csr")
}
