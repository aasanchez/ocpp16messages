//go:build !functional && !integration

package certificatesigned_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// validConfFields returns ConfFields with every field set to a valid value.
func validConfFields() certificatesigned.ConfFields {
	return certificatesigned.ConfFields{
		Status: types.CertificateSignedStatusEnumTypeAccepted,
	}
}

func TestNewConf(t *testing.T) {
	t.Parallel()

	fields := validConfFields()

	msg, err := certificatesigned.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := msg.Status(); got != fields.Status {
		t.Errorf(testutil.ErrorMismatchValue, fields.Status, got)
	}
}

// NewConf reports every rule that the fields break.
func TestNewConf_Errors(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = testInvalid

	_, err := certificatesigned.NewConf(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "status",
	)
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = ""

	_, err := certificatesigned.NewConf(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}
