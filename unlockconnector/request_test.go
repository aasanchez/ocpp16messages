//go:build !functional && !integration

package unlockconnector_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testConnectorId  = 1
	wholeChargePoint = 0
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	req, err := unlockconnector.NewReq(unlockconnector.ReqFields{
		ConnectorId: testutil.Integer(testConnectorId),
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := req.ConnectorId().Value(); got != testConnectorId {
		t.Errorf(testutil.ErrorMismatchValue, testConnectorId, got)
	}
}

// Section 6.53 requires connectorId > 0, so 0 is rejected.
func TestNewReq_ZeroConnectorId(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.NewReq(unlockconnector.ReqFields{
		ConnectorId: testutil.Integer(wholeChargePoint),
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "connectorId")
}
