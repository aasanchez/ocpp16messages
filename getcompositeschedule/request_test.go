//go:build !functional && !integration

package getcompositeschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	gridConnection = 0
	testDuration   = 3600
)

// connectorId 0 asks for the schedule of the grid connection (section 6.21).
// A change to the pointer the caller passed in does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	unit := types.ChargingRateUnitTypeW
	fields := getcompositeschedule.ReqFields{
		ConnectorId:      testutil.Integer(gridConnection),
		Duration:         testutil.Integer(testDuration),
		ChargingRateUnit: &unit,
	}

	req, err := getcompositeschedule.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.ChargingRateUnit = types.ChargingRateUnitTypeA

	if got := *req.ChargingRateUnit(); got != types.ChargingRateUnitTypeW {
		t.Errorf(testutil.ErrorMismatch, types.ChargingRateUnitTypeW, got)
	}

	if got := req.Duration().Value(); got != testDuration {
		t.Errorf(testutil.ErrorMismatchValue, testDuration, got)
	}

	if got := req.ConnectorId().Value(); got != gridConnection {
		t.Errorf(testutil.ErrorMismatchValue, gridConnection, got)
	}
}

func TestNewReq_InvalidChargingRateUnit(t *testing.T) {
	t.Parallel()

	unit := types.ChargingRateUnitType("kW")

	_, err := getcompositeschedule.NewReq(getcompositeschedule.ReqFields{
		ConnectorId:      testutil.Integer(gridConnection),
		Duration:         testutil.Integer(testDuration),
		ChargingRateUnit: &unit,
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "chargingRateUnit")
}
