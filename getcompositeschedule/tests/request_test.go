package getcompositeschedule_test

import (
	"strings"
	"testing"

	gcs "github.com/aasanchez/ocpp16messages/getcompositeschedule"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

const (
	errConnectorId      = "connectorId"
	errDuration         = "duration"
	errChargingRateUnit = "chargingRateUnit"

	valueZero       = 0
	valueOne        = 1
	valueThreeHund  = 300
	valueSixHund    = 600
	valueNegative   = -1
	valueExceedsMax = 2147483648

	chargingRateUnitNotNil = "ChargingRateUnit should not be nil"
)

func strPtr(v string) *string {
	return &v
}

func TestReq_Valid_RequiredFieldsOnly(t *testing.T) {
	t.Parallel()

	req, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueThreeHund,
		ChargingRateUnit: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valueOne {
		t.Errorf(testutil.ErrorMismatchValue, valueOne, req.ConnectorId.Value())
	}

	if req.Duration.Value() != valueThreeHund {
		t.Errorf(testutil.ErrorMismatchValue, valueThreeHund, req.Duration.Value())
	}

	if req.ChargingRateUnit != nil {
		t.Errorf("ChargingRateUnit should be nil, got %v", req.ChargingRateUnit)
	}
}

func TestReq_Valid_ConnectorIdZero(t *testing.T) {
	t.Parallel()

	req, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueZero,
		Duration:         valueThreeHund,
		ChargingRateUnit: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valueZero {
		t.Errorf(testutil.ErrorMismatchValue, valueZero, req.ConnectorId.Value())
	}
}

func TestReq_Valid_WithChargingRateUnitWatts(t *testing.T) {
	t.Parallel()

	req, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueThreeHund,
		ChargingRateUnit: strPtr("W"),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ChargingRateUnit == nil {
		t.Fatal(chargingRateUnitNotNil)
	}

	if *req.ChargingRateUnit != types.ChargingRateUnitWatts {
		t.Errorf(
			testutil.ErrorMismatch,
			types.ChargingRateUnitWatts,
			*req.ChargingRateUnit,
		)
	}
}

func TestReq_Valid_WithChargingRateUnitAmperes(t *testing.T) {
	t.Parallel()

	req, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueSixHund,
		ChargingRateUnit: strPtr("A"),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ChargingRateUnit == nil {
		t.Fatal(chargingRateUnitNotNil)
	}

	if *req.ChargingRateUnit != types.ChargingRateUnitAmperes {
		t.Errorf(
			testutil.ErrorMismatch,
			types.ChargingRateUnitAmperes,
			*req.ChargingRateUnit,
		)
	}
}

func TestReq_Invalid_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueNegative,
		Duration:         valueThreeHund,
		ChargingRateUnit: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative ConnectorId")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_Invalid_ConnectorIdExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueExceedsMax,
		Duration:         valueThreeHund,
		ChargingRateUnit: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "ConnectorId exceeds max")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_Invalid_NegativeDuration(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueNegative,
		ChargingRateUnit: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative Duration")
	}

	if !strings.Contains(err.Error(), errDuration) {
		t.Errorf(testutil.ErrorWantContains, err, errDuration)
	}
}

func TestReq_Invalid_DurationExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueExceedsMax,
		ChargingRateUnit: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "Duration exceeds max")
	}

	if !strings.Contains(err.Error(), errDuration) {
		t.Errorf(testutil.ErrorWantContains, err, errDuration)
	}
}

func TestReq_Invalid_ChargingRateUnit(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueThreeHund,
		ChargingRateUnit: strPtr("X"),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid ChargingRateUnit")
	}

	if !strings.Contains(err.Error(), errChargingRateUnit) {
		t.Errorf(testutil.ErrorWantContains, err, errChargingRateUnit)
	}
}

func TestReq_Invalid_EmptyChargingRateUnit(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueThreeHund,
		ChargingRateUnit: strPtr(""),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty ChargingRateUnit")
	}

	if !strings.Contains(err.Error(), errChargingRateUnit) {
		t.Errorf(testutil.ErrorWantContains, err, errChargingRateUnit)
	}
}

func TestReq_Invalid_LowercaseChargingRateUnit(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueOne,
		Duration:         valueThreeHund,
		ChargingRateUnit: strPtr("w"),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "lowercase ChargingRateUnit")
	}

	if !strings.Contains(err.Error(), errChargingRateUnit) {
		t.Errorf(testutil.ErrorWantContains, err, errChargingRateUnit)
	}
}

func TestReq_Invalid_MultipleErrors(t *testing.T) {
	t.Parallel()

	_, err := gcs.Req(gcs.ReqInput{
		ConnectorId:      valueNegative,
		Duration:         valueNegative,
		ChargingRateUnit: strPtr("X"),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "multiple invalid fields")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}

	if !strings.Contains(err.Error(), errDuration) {
		t.Errorf(testutil.ErrorWantContains, err, errDuration)
	}

	if !strings.Contains(err.Error(), errChargingRateUnit) {
		t.Errorf(testutil.ErrorWantContains, err, errChargingRateUnit)
	}
}
