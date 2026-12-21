//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// validConfFields returns ConfFields with every field set to a valid value.
func validConfFields() getinstalledcertificateids.ConfFields {
	return getinstalledcertificateids.ConfFields{
		Status: types.GetInstalledCertificateStatusEnumTypeAccepted,
		CertificateHashData: []types.CertificateHashDataType{
			testutil.CertificateHashData(),
		},
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewConf(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	want := validConfFields()

	msg, err := getinstalledcertificateids.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	fields.CertificateHashData[first] = types.CertificateHashDataType{}
	msg.CertificateHashData()[first] = types.CertificateHashDataType{}

	fields = want

	if got := msg.Status(); got != fields.Status {
		t.Errorf(testutil.ErrorMismatchValue, fields.Status, got)
	}

	if got := msg.CertificateHashData(); len(
		got,
	) != len(
		fields.CertificateHashData,
	) ||
		got[first].String() != fields.CertificateHashData[first].String() {
		t.Errorf(testutil.ErrorMismatchValue, fields.CertificateHashData, got)
	}
}

func TestNewConf_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.CertificateHashData = nil

	msg, err := getinstalledcertificateids.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if msg.CertificateHashData() != nil {
		t.Errorf("NewConf() = %+v, want no optional field", msg)
	}
}

// NewConf reports every rule that the fields break.
func TestNewConf_Errors(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = testInvalid
	fields.CertificateHashData = []types.CertificateHashDataType{{}}

	_, err := getinstalledcertificateids.NewConf(fields)

	testutil.AssertFields(
		t,
		err,
		types.ErrInvalidValue,
		"status",
		"certificateHashData[0].hashAlgorithm",
	)
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = ""

	_, err := getinstalledcertificateids.NewConf(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}
