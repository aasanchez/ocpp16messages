//go:build !functional && !integration

package getconfiguration_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testKey     = "HeartbeatInterval"
	testChanged = "MeterValueSampleInterval"
	first       = 0
)

// A change to the list the caller passed in, or to a list the accessor
// returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	keys := []types.CiString50Type{testutil.CiString50(testKey)}

	req := getconfiguration.NewReq(getconfiguration.ReqFields{Key: keys})

	keys[first] = testutil.CiString50(testChanged)
	req.Key()[first] = testutil.CiString50(testChanged)

	if got := req.Key()[first].String(); got != testKey {
		t.Errorf(testutil.ErrorMismatch, testKey, got)
	}
}

// key is 0..*: nil means the message has no key, and an empty list stays
// empty.
func TestNewReq_NilAndEmpty(t *testing.T) {
	t.Parallel()

	req := getconfiguration.NewReq(getconfiguration.ReqFields{Key: nil})
	if req.Key() != nil {
		t.Errorf("Key() = %v, want nil", req.Key())
	}

	req = getconfiguration.NewReq(getconfiguration.ReqFields{
		Key: []types.CiString50Type{},
	})
	if req.Key() == nil {
		t.Errorf(testutil.ErrorWantNonNil, "Key()")
	}
}
