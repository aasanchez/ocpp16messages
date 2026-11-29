package clearcache_test

import (
	"testing"

	cc "github.com/aasanchez/ocpp16messages/v2/clearcache"
	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
)

func TestReq_Valid_EmptyInput(t *testing.T) {
	t.Parallel()

	_, err := cc.Req(cc.ReqInput{})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_AlwaysSucceeds(t *testing.T) {
	t.Parallel()

	req, err := cc.Req(cc.ReqInput{})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	// Verify the returned message is the zero value
	expected := cc.ReqMessage{}
	if req != expected {
		t.Errorf(testutil.ErrorMismatchValue, expected, req)
	}
}
