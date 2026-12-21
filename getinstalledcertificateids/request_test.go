//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
	// first is the index of the first item of a list.
	first = 0
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() getinstalledcertificateids.ReqFields {
	certificateType := types.CertificateUseEnumTypeCentralSystemRootCertificate

	return getinstalledcertificateids.ReqFields{
		CertificateType: certificateType,
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()

	msg, err := getinstalledcertificateids.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := msg.CertificateType(); got != fields.CertificateType {
		t.Errorf(testutil.ErrorMismatchValue, fields.CertificateType, got)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateType = testInvalid

	_, err := getinstalledcertificateids.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "certificateType",
	)
}

func TestNewReq_EmptyCertificateType(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.CertificateType = ""

	_, err := getinstalledcertificateids.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "certificateType")
}
