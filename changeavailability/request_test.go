//go:build !functional && !integration

package changeavailability_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	negative         = -1
	wholeChargePoint = 0
	unknown          = "Unknown"
)

// connectorId 0 designates the Charge Point and all its connectors (section
// 6.7).
func TestNewReq(t *testing.T) {
	t.Parallel()

	req, err := changeavailability.NewReq(changeavailability.ReqFields{
		ConnectorId: testutil.Integer(wholeChargePoint),
		Type:        types.AvailabilityTypeInoperative,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := req.ConnectorId().Value(); got != wholeChargePoint {
		t.Errorf(testutil.ErrorMismatchValue, wholeChargePoint, got)
	}

	if req.Type() != types.AvailabilityTypeInoperative {
		t.Errorf(testutil.ErrorMismatch, "Inoperative", req.Type())
	}
}

func TestNewReq_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	_, err := changeavailability.NewReq(changeavailability.ReqFields{
		ConnectorId: testutil.Integer(negative),
		Type:        types.AvailabilityTypeOperative,
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "connectorId")
}

func TestNewReq_EmptyType(t *testing.T) {
	t.Parallel()

	_, err := changeavailability.NewReq(changeavailability.ReqFields{
		ConnectorId: testutil.Integer(wholeChargePoint),
		Type:        "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "type")
}

func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	_, err := changeavailability.NewReq(changeavailability.ReqFields{
		ConnectorId: testutil.Integer(negative),
		Type:        unknown,
	})

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "connectorId", "type",
	)
}
