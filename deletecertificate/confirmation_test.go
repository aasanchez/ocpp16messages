//go:build !functional && !integration

package deletecertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// validConfFields returns ConfFields with every field set to a valid value.
func validConfFields() deletecertificate.ConfFields {
	return deletecertificate.ConfFields{
		Status: types.DeleteCertificateStatusEnumTypeAccepted,
	}
}

func TestNewConf(t *testing.T) {
	t.Parallel()

	fields := validConfFields()

	msg, err := deletecertificate.NewConf(fields)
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

	_, err := deletecertificate.NewConf(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "status",
	)
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = ""

	_, err := deletecertificate.NewConf(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}
