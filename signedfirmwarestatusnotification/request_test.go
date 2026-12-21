//go:build !functional && !integration

package signedfirmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// testRequestId is the requestId of the tests.
	testRequestId = 42
	// testChanged is the value that the tests write to a copy.
	testChanged = 99
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() signedfirmwarestatusnotification.ReqFields {
	requestId := testutil.Integer(testRequestId)

	return signedfirmwarestatusnotification.ReqFields{
		Status:    types.FirmwareStatusEnumTypeDownloaded,
		RequestId: &requestId,
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	want := validReqFields()

	msg, err := signedfirmwarestatusnotification.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.RequestId = testutil.Integer(testChanged)
	*msg.RequestId() = testutil.Integer(testChanged)

	fields = want

	if got := msg.Status(); got != fields.Status {
		t.Errorf(testutil.ErrorMismatchValue, fields.Status, got)
	}

	if got := msg.RequestId(); got == nil || *got != *fields.RequestId {
		t.Errorf(testutil.ErrorMismatchValue, *fields.RequestId, got)
	}
}

func TestNewReq_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.RequestId = nil

	msg, err := signedfirmwarestatusnotification.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if msg.RequestId() != nil {
		t.Errorf("NewReq() = %+v, want no optional field", msg)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Status = testInvalid

	_, err := signedfirmwarestatusnotification.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "status",
	)
}

func TestNewReq_EmptyStatus(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Status = ""

	_, err := signedfirmwarestatusnotification.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}
