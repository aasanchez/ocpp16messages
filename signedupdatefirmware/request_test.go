//go:build !functional && !integration

package signedupdatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
)

const (
	// testRequestId is the requestId of the tests.
	testRequestId = 42
	// testRetries is the retries value of the tests.
	testRetries = 3
	// testRetryInterval is the retryInterval of the tests, in seconds.
	testRetryInterval = 60
	// testChanged is the value that the tests write to a copy.
	testChanged = 99
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() signedupdatefirmware.ReqFields {
	retries := testutil.Integer(testRetries)
	retryInterval := testutil.Integer(testRetryInterval)

	return signedupdatefirmware.ReqFields{
		Retries:       &retries,
		RetryInterval: &retryInterval,
		RequestId:     testutil.Integer(testRequestId),
		Firmware:      testutil.Firmware(),
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	want := validReqFields()

	msg := signedupdatefirmware.NewReq(fields)

	*fields.Retries = testutil.Integer(testChanged)
	*msg.Retries() = testutil.Integer(testChanged)
	*fields.RetryInterval = testutil.Integer(testChanged)
	*msg.RetryInterval() = testutil.Integer(testChanged)

	fields = want

	if got := msg.Retries(); got == nil || *got != *fields.Retries {
		t.Errorf(testutil.ErrorMismatchValue, *fields.Retries, got)
	}

	if got := msg.RetryInterval(); got == nil || *got != *fields.RetryInterval {
		t.Errorf(testutil.ErrorMismatchValue, *fields.RetryInterval, got)
	}

	if got := msg.RequestId(); got != fields.RequestId {
		t.Errorf(testutil.ErrorMismatchValue, fields.RequestId, got)
	}

	gotFirmware := msg.Firmware()
	if gotFirmware.String() != fields.Firmware.String() {
		t.Errorf(testutil.ErrorMismatchValue, fields.Firmware, gotFirmware)
	}
}

func TestNewReq_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Retries = nil
	fields.RetryInterval = nil

	msg := signedupdatefirmware.NewReq(fields)

	if msg.Retries() != nil || msg.RetryInterval() != nil {
		t.Errorf("NewReq() = %+v, want no optional field", msg)
	}
}
