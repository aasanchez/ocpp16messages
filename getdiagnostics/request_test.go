//go:build !functional && !integration

package getdiagnostics_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const (
	testLocation  = "ftp://example.com/diagnostics/"
	testStartTime = "2025-01-01T00:00:00Z"
	testChanged   = "2025-02-01T00:00:00Z"
	testRetries   = 3
	testChangedN  = 4
)

// A change to a pointer the caller passed in, or to a pointer an accessor
// returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(testRetries)
	startTime := testutil.DateTime(testStartTime)
	fields := getdiagnostics.ReqFields{
		Location:      testLocation,
		Retries:       &retries,
		RetryInterval: nil,
		StartTime:     &startTime,
		StopTime:      nil,
	}

	req := getdiagnostics.NewReq(fields)

	*fields.Retries = testutil.Integer(testChangedN)
	*fields.StartTime = testutil.DateTime(testChanged)
	*req.Retries() = testutil.Integer(testChangedN)

	if req.Location() != testLocation {
		t.Errorf(testutil.ErrorMismatch, testLocation, req.Location())
	}

	if got := req.Retries().Value(); got != testRetries {
		t.Errorf(testutil.ErrorMismatchValue, testRetries, got)
	}

	if got := req.StartTime().String(); got != testStartTime {
		t.Errorf(testutil.ErrorMismatch, testStartTime, got)
	}

	if req.RetryInterval() != nil || req.StopTime() != nil {
		t.Errorf("NewReq() = %+v, want nil optional fields", req)
	}
}

// location is an anyURI (section 6.25). The package does not check it, so
// any text, also text longer than 255 characters, is kept as it is.
func TestNewReq_AnyLocation(t *testing.T) {
	t.Parallel()

	location := testutil.NonPrintable

	req := getdiagnostics.NewReq(getdiagnostics.ReqFields{
		Location:      location,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})

	if req.Location() != location {
		t.Errorf(testutil.ErrorMismatch, location, req.Location())
	}
}
