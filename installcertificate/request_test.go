//go:build !functional && !integration

package installcertificate_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
	// tooLongCertificate is one character more than the maximum length of
	// certificate (string[0..5500]).
	tooLongCertificate = 5500 + 1
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() installcertificate.ReqFields {
	certificateType := types.CertificateUseEnumTypeCentralSystemRootCertificate

	return installcertificate.ReqFields{
		CertificateType: certificateType,
		Certificate:     "-----BEGIN CERTIFICATE-----",
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()

	msg, err := installcertificate.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := msg.CertificateType(); got != fields.CertificateType {
		t.Errorf(testutil.ErrorMismatchValue, fields.CertificateType, got)
	}

	if got := msg.Certificate(); got != fields.Certificate {
		t.Errorf(testutil.ErrorMismatchValue, fields.Certificate, got)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateType = testInvalid
	fields.Certificate = strings.Repeat("A", tooLongCertificate)

	_, err := installcertificate.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "certificateType", "certificate",
	)
}

func TestNewReq_EmptyCertificateType(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateType = ""

	_, err := installcertificate.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "certificateType")
}

// TestNewReq_PEMText checks that certificate, PEM text, accepts line breaks but
// no other control character (OCPP 1.6 section 2.2, A00.FR.507).
func TestNewReq_PEMText(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Certificate = "-----BEGIN-----\r\nMIIB\n-----END-----\n"

	_, err := installcertificate.NewReq(fields)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	fields.Certificate = "-----BEGIN-----\tMIIB"

	_, err = installcertificate.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrInvalidValue, "certificate")
}
