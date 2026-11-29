package unlockconnector_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	uc "github.com/aasanchez/ocpp16messages/v2/unlockconnector"
)

const (
	testConnectorIdValid = 1
	testConnectorIdTwo   = 2
	testConnectorIdMax   = 2147483647
	testConnectorIdZero  = 0
	testConnectorIdOver  = 2147483648
	testConnectorIdNeg   = -1
	errConnectorId       = "connectorId"
)

func TestReq_Valid(t *testing.T) {
	t.Parallel()

	req, err := uc.Req(uc.ReqInput{ConnectorId: testConnectorIdValid})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != uint32(testConnectorIdValid) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			uint32(testConnectorIdValid),
			req.ConnectorId.Value(),
		)
	}
}

func TestReq_Valid_ConnectorTwo(t *testing.T) {
	t.Parallel()

	req, err := uc.Req(uc.ReqInput{ConnectorId: testConnectorIdTwo})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != uint32(testConnectorIdTwo) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			uint32(testConnectorIdTwo),
			req.ConnectorId.Value(),
		)
	}
}

func TestReq_Valid_Max(t *testing.T) {
	t.Parallel()

	req, err := uc.Req(uc.ReqInput{ConnectorId: testConnectorIdMax})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != uint32(testConnectorIdMax) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			uint32(testConnectorIdMax),
			req.ConnectorId.Value(),
		)
	}
}

func TestReq_Invalid_ConnectorIdZero(t *testing.T) {
	t.Parallel()

	_, err := uc.Req(uc.ReqInput{ConnectorId: testConnectorIdZero})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "connectorId zero")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_Invalid_ConnectorIdNegative(t *testing.T) {
	t.Parallel()

	_, err := uc.Req(uc.ReqInput{ConnectorId: testConnectorIdNeg})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative connectorId")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

func TestReq_Invalid_ConnectorIdExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := uc.Req(uc.ReqInput{ConnectorId: testConnectorIdOver})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "connectorId exceeds max")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}
