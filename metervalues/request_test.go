//go:build !functional && !integration

package metervalues_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/metervalues"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testConnectorId   = 1
	testTransactionId = 123
	testTimestamp     = "2025-01-02T15:00:00Z"
	testValue         = "100"
	testChanged       = "200"
	negative          = -1
	first             = 0
	wholeChargePoint  = 0
)

func meterValues() []types.MeterValue {
	return []types.MeterValue{
		testutil.SimpleMeterValue(testTimestamp, testValue),
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	transactionId := testutil.Integer(testTransactionId)

	req, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   testutil.Integer(testConnectorId),
		TransactionId: &transactionId,
		MeterValue:    meterValues(),
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := req.ConnectorId().Value(); got != testConnectorId {
		t.Errorf(testutil.ErrorMismatchValue, testConnectorId, got)
	}

	if got := req.TransactionId().Value(); got != testTransactionId {
		t.Errorf(testutil.ErrorMismatchValue, testTransactionId, got)
	}

	got := req.MeterValue()[first].SampledValue()[first].Value()
	if got != testValue {
		t.Errorf(testutil.ErrorMismatch, testValue, got)
	}
}

// connectorId 0 designates the main powermeter (section 6.31), and the spec
// gives transactionId no bound, so a negative transactionId is valid.
func TestNewReq_Bounds(t *testing.T) {
	t.Parallel()

	transactionId := testutil.Integer(negative)

	req, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   testutil.Integer(wholeChargePoint),
		TransactionId: &transactionId,
		MeterValue:    meterValues(),
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionId().Value() != negative {
		t.Errorf(
			testutil.ErrorMismatchValue, negative, req.TransactionId().Value(),
		)
	}
}

func TestNewReq_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	_, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   testutil.Integer(negative),
		TransactionId: nil,
		MeterValue:    meterValues(),
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "connectorId")
}

func TestNewReq_EmptyMeterValue(t *testing.T) {
	t.Parallel()

	_, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   testutil.Integer(testConnectorId),
		TransactionId: nil,
		MeterValue:    nil,
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "meterValue")
}

func TestNewReq_ZeroMeterValue(t *testing.T) {
	t.Parallel()

	_, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   testutil.Integer(negative),
		TransactionId: nil,
		MeterValue: []types.MeterValue{
			testutil.SimpleMeterValue(testTimestamp, testValue),
			{},
		},
	})

	testutil.AssertFields(
		t, err, types.ErrEmptyValue,
		"connectorId", "meterValue[1].sampledValue",
	)
}

// A change to the list the caller passed in, or to a list an accessor
// returned, does not change the message.
func TestNewReq_Immutable(t *testing.T) {
	t.Parallel()

	values := meterValues()

	req, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   testutil.Integer(testConnectorId),
		TransactionId: nil,
		MeterValue:    values,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	changed := testutil.SimpleMeterValue(testTimestamp, testChanged)
	values[first] = changed
	req.MeterValue()[first] = changed

	got := req.MeterValue()[first].SampledValue()[first].Value()
	if got != testValue {
		t.Errorf(testutil.ErrorMismatch, testValue, got)
	}

	if req.TransactionId() != nil {
		t.Errorf("TransactionId() = %v, want nil", req.TransactionId())
	}
}
