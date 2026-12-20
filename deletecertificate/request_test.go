//go:build !functional && !integration

package deletecertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() deletecertificate.ReqFields {
	return deletecertificate.ReqFields{
		CertificateHashData: testutil.CertificateHashData(),
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()

	msg, err := deletecertificate.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	gotCertificateHashData := msg.CertificateHashData()
	if gotCertificateHashData.String() != fields.CertificateHashData.String() {
		t.Errorf(
			testutil.ErrorMismatchValue,
			fields.CertificateHashData,
			gotCertificateHashData,
		)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateHashData = types.CertificateHashDataType{}

	_, err := deletecertificate.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrEmptyValue, "certificateHashData.hashAlgorithm",
	)
}
