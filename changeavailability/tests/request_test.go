package changeavailability_test

import (
	"strings"
	"testing"

	ca "github.com/aasanchez/ocpp16messages/v2/changeavailability"
	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

const (
	errConnectorId = "connectorId"
	errType        = "type"

	typeOperative   = "Operative"
	typeInoperative = "Inoperative"

	valueZero       = 0
	valuePositive   = 1
	valueMaxInteger = 2147483647
	valueExceedsMax = 2147483648
	valueNegative   = -1
)

func TestReq_Valid_ConnectorZero_Inoperative(t *testing.T) {
	t.Parallel()

	input := ca.ReqInput{ConnectorId: valueZero, Type: typeInoperative}

	req, err := ca.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueZero,
			req.ConnectorId.Value(),
		)
	}

	if req.Type != types.AvailabilityTypeInoperative {
		t.Errorf(
			testutil.ErrorMismatchValue,
			types.AvailabilityTypeInoperative,
			req.Type,
		)
	}
}

func TestReq_Valid_ConnectorOne_Operative(t *testing.T) {
	t.Parallel()

	input := ca.ReqInput{ConnectorId: valuePositive, Type: typeOperative}

	req, err := ca.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valuePositive {
		t.Errorf(
			testutil.ErrorMismatchValue, valuePositive, req.ConnectorId.Value(),
		)
	}

	if req.Type != types.AvailabilityTypeOperative {
		t.Errorf(
			testutil.ErrorMismatchValue,
			types.AvailabilityTypeOperative,
			req.Type,
		)
	}
}

func TestReq_Valid_MaxConnectorId(t *testing.T) {
	t.Parallel()

	input := ca.ReqInput{ConnectorId: valueMaxInteger, Type: typeOperative}

	req, err := ca.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valueMaxInteger {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueMaxInteger,
			req.ConnectorId.Value(),
		)
	}
}

func TestReq_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	input := ca.ReqInput{ConnectorId: valueNegative, Type: typeOperative}

	_, err := ca.Req(input)
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative connector ID")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_ExceedsMaxConnectorId(t *testing.T) {
	t.Parallel()

	input := ca.ReqInput{ConnectorId: valueExceedsMax, Type: typeOperative}

	_, err := ca.Req(input)
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "connector ID exceeds max")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_InvalidType_Empty(t *testing.T) {
	t.Parallel()

	_, err := ca.Req(ca.ReqInput{ConnectorId: valuePositive, Type: ""})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty type")
	}

	if !strings.Contains(err.Error(), errType) {
		t.Errorf(testutil.ErrorWantContains, err, errType)
	}
}

func TestReq_InvalidType_Unknown(t *testing.T) {
	t.Parallel()

	_, err := ca.Req(ca.ReqInput{ConnectorId: valuePositive, Type: "Unknown"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "unknown type")
	}

	if !strings.Contains(err.Error(), errType) {
		t.Errorf(testutil.ErrorWantContains, err, errType)
	}
}

func TestReq_InvalidType_Lowercase(t *testing.T) {
	t.Parallel()

	_, err := ca.Req(ca.ReqInput{ConnectorId: valuePositive, Type: "operative"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "lowercase type")
	}

	if !strings.Contains(err.Error(), errType) {
		t.Errorf(testutil.ErrorWantContains, err, errType)
	}
}

func TestReq_MultipleErrors_NegativeConnectorAndInvalidType(t *testing.T) {
	t.Parallel()

	_, err := ca.Req(ca.ReqInput{ConnectorId: valueNegative, Type: "Unknown"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "multiple invalid fields")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}

	if !strings.Contains(err.Error(), errType) {
		t.Errorf(testutil.ErrorWantContains, err, errType)
	}
}
