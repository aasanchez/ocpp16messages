//go:build !functional && !integration

package getlog_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// validConfFields returns ConfFields with every field set to a valid value.
func validConfFields() getlog.ConfFields {
	filename := "security-log.zip"

	return getlog.ConfFields{
		Status:   types.LogStatusEnumTypeAccepted,
		Filename: &filename,
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewConf(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	want := validConfFields()

	msg, err := getlog.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.Filename = "changed"
	*msg.Filename() = "changed"

	fields = want

	if got := msg.Status(); got != fields.Status {
		t.Errorf(testutil.ErrorMismatchValue, fields.Status, got)
	}

	if got := msg.Filename(); got == nil || *got != *fields.Filename {
		t.Errorf(testutil.ErrorMismatchValue, *fields.Filename, got)
	}
}

func TestNewConf_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Filename = nil

	msg, err := getlog.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if msg.Filename() != nil {
		t.Errorf("NewConf() = %+v, want no optional field", msg)
	}
}

// NewConf reports every rule that the fields break.
func TestNewConf_Errors(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = testInvalid
	longFilename := strings.Repeat("A", tooLongFilename)
	fields.Filename = &longFilename

	_, err := getlog.NewConf(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "status", "filename",
	)
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	fields.Status = ""

	_, err := getlog.NewConf(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

// TestNewConf_NotPrintableASCII checks the rule of OCPP 1.6 section 2.2 on
// filename.
func TestNewConf_NotPrintableASCII(t *testing.T) {
	t.Parallel()

	fields := validConfFields()
	filename := "security\x00log.zip"
	fields.Filename = &filename

	_, err := getlog.NewConf(fields)

	testutil.AssertFields(t, err, types.ErrInvalidValue, "filename")
}
