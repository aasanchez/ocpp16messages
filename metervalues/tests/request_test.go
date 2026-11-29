package metervalues_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/metervalues"
	types "github.com/aasanchez/ocpp16types"
)

const (
	validConnectorId     = 1
	validTimestampReq    = "2025-01-02T15:00:00Z"
	validValueReq        = "100"
	connectorIdZero      = 0
	validTransactionId   = 123
	expectedMeterCount1  = 1
	expectedMeterCount2  = 2
	fieldConnectorId     = "connectorId"
	fieldTransactionId   = "transactionId"
	fieldMeterValue      = "meterValue"
	negativeConnectorId  = -1
	invalidTransactionId = -1
)

func TestReq_ValidMinimalInput(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: nil,
		MeterValue: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: validTimestampReq,
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     validValueReq,
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	}

	req, err := metervalues.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != validConnectorId {
		t.Errorf(
			testutil.ErrorMismatchValue,
			validConnectorId,
			req.ConnectorId.Value(),
		)
	}

	if len(req.MeterValue) != expectedMeterCount1 {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedMeterCount1,
			len(req.MeterValue),
		)
	}
}

func TestReq_ValidWithTransactionId(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: new(validTransactionId),
		MeterValue: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: validTimestampReq,
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     validValueReq,
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	}

	req, err := metervalues.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionId == nil {
		t.Errorf(testutil.ErrorWantNonNil, "TransactionId")
	}

	if req.TransactionId.Value() != validTransactionId {
		t.Errorf(
			testutil.ErrorMismatchValue,
			validTransactionId,
			req.TransactionId.Value(),
		)
	}
}

func TestReq_ValidConnectorIdZero(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   connectorIdZero,
		TransactionId: nil,
		MeterValue: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: validTimestampReq,
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     validValueReq,
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	}

	req, err := metervalues.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != connectorIdZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			connectorIdZero,
			req.ConnectorId.Value(),
		)
	}
}

func TestReq_ValidMultipleMeterValues(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: nil,
		MeterValue: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: "2025-01-02T15:00:00Z",
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     "100",
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
			{
				Timestamp: "2025-01-02T15:05:00Z",
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     "150",
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	}

	req, err := metervalues.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(req.MeterValue) != expectedMeterCount2 {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedMeterCount2,
			len(req.MeterValue),
		)
	}
}

func TestReq_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   negativeConnectorId,
		TransactionId: nil,
		MeterValue: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: validTimestampReq,
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     validValueReq,
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	}

	_, err := metervalues.Req(input)
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative connector id")
	}

	if !strings.Contains(err.Error(), fieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, fieldConnectorId)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_NegativeTransactionIdAccepted(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: new(invalidTransactionId),
		MeterValue: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: validTimestampReq,
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     validValueReq,
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	}

	_, err := metervalues.Req(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_EmptyMeterValue(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: nil,
		MeterValue:    testutil.MeterValues([]testutil.MeterValueInput{}),
	}

	_, err := metervalues.Req(input)
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty meter value")
	}

	if !strings.Contains(err.Error(), fieldMeterValue) {
		t.Errorf(testutil.ErrorWantContains, err, fieldMeterValue)
	}
}

func TestReq_NilMeterValue(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: nil,
		MeterValue:    nil,
	}

	_, err := metervalues.Req(input)
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "nil meter value")
	}

	if !strings.Contains(err.Error(), fieldMeterValue) {
		t.Errorf(testutil.ErrorWantContains, err, fieldMeterValue)
	}
}

// The zero value of types.MeterValue has no timestamp and no sampledValue,
// so the message rejects it.
func TestReq_InvalidMeterValue(t *testing.T) {
	t.Parallel()

	_, err := metervalues.Req(metervalues.ReqInput{
		ConnectorId:   validConnectorId,
		TransactionId: nil,
		MeterValue:    []types.MeterValue{{}},
	})
	if err == nil {
		t.Fatal("Req() error = nil, want error for zero meter value")
	}

	if !strings.Contains(err.Error(), "meterValue[0]") {
		t.Errorf(testutil.ErrorWantContains, err, "meterValue[0]")
	}
}

func TestReq_MultipleErrors(t *testing.T) {
	t.Parallel()

	input := metervalues.ReqInput{
		ConnectorId:   negativeConnectorId,
		TransactionId: new(testutil.Int32Overflow),
		MeterValue:    nil,
	}

	_, err := metervalues.Req(input)
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "multiple errors")
	}

	if !strings.Contains(err.Error(), fieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, fieldConnectorId)
	}

	if !strings.Contains(err.Error(), fieldTransactionId) {
		t.Errorf(testutil.ErrorWantContains, err, fieldTransactionId)
	}

	if !strings.Contains(err.Error(), fieldMeterValue) {
		t.Errorf(testutil.ErrorWantContains, err, fieldMeterValue)
	}
}

func TestReq_ConnectorIdOutOfRange(t *testing.T) {
	t.Parallel()

	_, err := metervalues.Req(metervalues.ReqInput{
		ConnectorId:   testutil.Int32Overflow,
		TransactionId: nil,
		MeterValue:    nil,
	})
	if err == nil {
		t.Fatal("Req() error = nil, want error for connectorId out of range")
	}

	if !strings.Contains(err.Error(), fieldConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, fieldConnectorId)
	}
}
