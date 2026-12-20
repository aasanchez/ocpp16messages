//go:build !functional && !integration

package certificatesigned_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// tooLongCertificateChain is one character more than the maximum length of
	// certificateChain (string[0..10000]).
	tooLongCertificateChain = 10000 + 1
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() certificatesigned.ReqFields {
	return certificatesigned.ReqFields{
		CertificateChain: "-----BEGIN CERTIFICATE-----",
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()

	msg, err := certificatesigned.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := msg.CertificateChain(); got != fields.CertificateChain {
		t.Errorf(testutil.ErrorMismatchValue, fields.CertificateChain, got)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateChain = strings.Repeat("A", tooLongCertificateChain)

	_, err := certificatesigned.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "certificateChain",
	)
}

// TestNewReq_PEMText checks that certificateChain, PEM text, accepts line
// breaks but no other control character (section 2.2, A00.FR.507).
func TestNewReq_PEMText(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateChain = "-----BEGIN-----\r\nMIIB\n-----END-----\n"

	_, err := certificatesigned.NewReq(fields)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	fields.CertificateChain = "-----BEGIN-----\tMIIB"

	_, err = certificatesigned.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrInvalidValue, "certificateChain")
}
