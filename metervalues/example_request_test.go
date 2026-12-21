//go:build !functional && !integration

package metervalues_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16messages/metervalues"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleConnectorId   = 1
	exampleTransactionId = 42
	exampleTimestamp     = "2025-01-02T15:00:00Z"
	exampleValue         = "12500"
	outputError          = "Error:"
	outputConnectorId    = "ConnectorId:"
	firstItem            = 0
)

// ExampleNewReq builds a MeterValues.req message with
// a single meter value containing one sampled value. Build each meter value
// with the constructors of ocpp16types.
func ExampleNewReq() {
	timestamp, err := types.NewDateTime(exampleTimestamp)
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	sampledValue, err := types.NewSampledValue(types.SampledValueFields{
		Value:     exampleValue,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	meterValue, err := types.NewMeterValue(types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: []types.SampledValue{sampledValue},
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	req, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   connectorId,
		TransactionId: nil,
		MeterValue:    []types.MeterValue{meterValue},
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	fmt.Println(outputConnectorId, req.ConnectorId().Value())
	fmt.Println("MeterValue count:", len(req.MeterValue()))
	got := req.MeterValue()[firstItem].SampledValue()[firstItem]
	fmt.Println("Value:", got.Value())
	// Output:
	// ConnectorId: 1
	// MeterValue count: 1
	// Value: 12500
}

// ExampleNewReq_withTransactionId builds a MeterValues.req message for a
// transaction.
func ExampleNewReq_withTransactionId() {
	timestamp, err := types.NewDateTime(exampleTimestamp)
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	sampledValue, err := types.NewSampledValue(types.SampledValueFields{
		Value:     exampleValue,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	meterValue, err := types.NewMeterValue(types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: []types.SampledValue{sampledValue},
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	transactionId, err := types.NewInteger(exampleTransactionId)
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	req, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   connectorId,
		TransactionId: &transactionId,
		MeterValue:    []types.MeterValue{meterValue},
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	fmt.Println(outputConnectorId, req.ConnectorId().Value())
	fmt.Println("TransactionId:", req.TransactionId().Value())
	// Output:
	// ConnectorId: 1
	// TransactionId: 42
}

// ExampleNewReq_emptyMeterValue shows the error for a message without
// meterValue. The spec gives meterValue the cardinality 1..*.
func ExampleNewReq_emptyMeterValue() {
	_, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   types.Integer{},
		TransactionId: nil,
		MeterValue:    []types.MeterValue{},
	})

	fmt.Println(errors.Is(err, types.ErrEmptyValue))
	// Output:
	// true
}
