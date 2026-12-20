//go:build !functional && !integration

package getlog_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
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
	// tooLongFilename is one character more than the maximum length of filename
	// (string[0..255]).
	tooLongFilename = 255 + 1
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() getlog.ReqFields {
	retries := testutil.Integer(testRetries)
	retryInterval := testutil.Integer(testRetryInterval)

	return getlog.ReqFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(testRequestId),
		Retries:       &retries,
		RetryInterval: &retryInterval,
		Log:           testutil.LogParameters(),
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	want := validReqFields()

	msg, err := getlog.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.Retries = testutil.Integer(testChanged)
	*msg.Retries() = testutil.Integer(testChanged)
	*fields.RetryInterval = testutil.Integer(testChanged)
	*msg.RetryInterval() = testutil.Integer(testChanged)

	checkReq(t, msg, want)
}

// checkReq checks that each accessor of msg returns the value in fields.
func checkReq(t *testing.T, msg getlog.Req, fields getlog.ReqFields) {
	t.Helper()

	if got := msg.LogType(); got != fields.LogType {
		t.Errorf(testutil.ErrorMismatchValue, fields.LogType, got)
	}

	if got := msg.RequestId(); got != fields.RequestId {
		t.Errorf(testutil.ErrorMismatchValue, fields.RequestId, got)
	}

	if got := msg.Retries(); got == nil || *got != *fields.Retries {
		t.Errorf(testutil.ErrorMismatchValue, *fields.Retries, got)
	}

	if got := msg.RetryInterval(); got == nil || *got != *fields.RetryInterval {
		t.Errorf(testutil.ErrorMismatchValue, *fields.RetryInterval, got)
	}

	gotLog := msg.Log()
	if gotLog.String() != fields.Log.String() {
		t.Errorf(testutil.ErrorMismatchValue, fields.Log, gotLog)
	}
}

func TestNewReq_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Retries = nil
	fields.RetryInterval = nil

	msg, err := getlog.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if msg.Retries() != nil || msg.RetryInterval() != nil {
		t.Errorf("NewReq() = %+v, want no optional field", msg)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.LogType = testInvalid

	_, err := getlog.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "logType",
	)
}

func TestNewReq_EmptyLogType(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.LogType = ""

	_, err := getlog.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "logType")
}
