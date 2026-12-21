//go:build !functional && !integration

package authorize_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const testIdTag = "RFID-TAG-12345"

func TestNewReq(t *testing.T) {
	t.Parallel()

	req := authorize.NewReq(authorize.ReqFields{
		IdTag: testutil.IdToken(testIdTag),
	})

	if got := req.IdTag().String(); got != testIdTag {
		t.Errorf(testutil.ErrorMismatch, testIdTag, got)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19), so the zero
// value of IdToken is a valid idTag.
func TestNewReq_ZeroValue(t *testing.T) {
	t.Parallel()

	req := authorize.NewReq(authorize.ReqFields{IdTag: types.IdToken{}})

	if got := req.IdTag().String(); got != "" {
		t.Errorf(testutil.ErrorMismatch, "", got)
	}
}
