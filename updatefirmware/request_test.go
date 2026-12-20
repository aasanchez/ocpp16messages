//go:build !functional && !integration

package updatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

const (
	testLocation     = "https://example.com/firmware.bin"
	testRetrieveDate = "2025-01-02T15:00:00Z"
	testInterval     = 60
	testChanged      = 120
)

// A change to a pointer the caller passed in, or to a pointer an accessor
// returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	retryInterval := testutil.Integer(testInterval)
	fields := updatefirmware.ReqFields{
		Location:      testLocation,
		Retries:       nil,
		RetrieveDate:  testutil.DateTime(testRetrieveDate),
		RetryInterval: &retryInterval,
	}

	req := updatefirmware.NewReq(fields)

	*fields.RetryInterval = testutil.Integer(testChanged)
	*req.RetryInterval() = testutil.Integer(testChanged)

	if req.Location() != testLocation {
		t.Errorf(testutil.ErrorMismatch, testLocation, req.Location())
	}

	if got := req.RetrieveDate().String(); got != testRetrieveDate {
		t.Errorf(testutil.ErrorMismatch, testRetrieveDate, got)
	}

	if got := req.RetryInterval().Value(); got != testInterval {
		t.Errorf(testutil.ErrorMismatchValue, testInterval, got)
	}

	if req.Retries() != nil {
		t.Errorf("Retries() = %v, want nil", req.Retries())
	}
}
