//go:build !functional && !integration

package changeconfiguration_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const (
	testKey   = "HeartbeatInterval"
	testValue = "300"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	req := changeconfiguration.NewReq(changeconfiguration.ReqFields{
		Key:   testutil.CiString50(testKey),
		Value: testutil.CiString500(testValue),
	})

	if got := req.Key().String(); got != testKey {
		t.Errorf(testutil.ErrorMismatch, testKey, got)
	}

	if got := req.Value().String(); got != testValue {
		t.Errorf(testutil.ErrorMismatch, testValue, got)
	}
}
