package metervalues_test

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/metervalues"
	types "github.com/aasanchez/ocpp16types"
)

const (
	exampleConnectorId   = 1
	exampleTransactionId = 42
	exampleTimestamp     = "2025-01-02T15:00:00Z"
	exampleValue         = "12500"
	outputError          = "Error:"
	outputConnectorId    = "ConnectorId:"
)

// ExampleReq demonstrates creating a valid MeterValues.req message with
// a single meter value containing one sampled value. Build each meter value
// with the constructors of ocpp16types.
func ExampleReq() {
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

	req, err := metervalues.Req(metervalues.ReqInput{
		ConnectorId:   exampleConnectorId,
		TransactionId: nil,
		MeterValue:    []types.MeterValue{meterValue},
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	fmt.Println(outputConnectorId, req.ConnectorId.Value())
	fmt.Println("MeterValue count:", len(req.MeterValue))
	fmt.Println("Value:", req.MeterValue[0].SampledValue()[0].Value())
	// Output:
	// ConnectorId: 1
	// MeterValue count: 1
	// Value: 12500
}

// ExampleReq_withTransactionId demonstrates creating a MeterValues.req
// message with an associated transaction ID.
func ExampleReq_withTransactionId() {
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

	transactionId := exampleTransactionId

	req, err := metervalues.Req(metervalues.ReqInput{
		ConnectorId:   exampleConnectorId,
		TransactionId: &transactionId,
		MeterValue:    []types.MeterValue{meterValue},
	})
	if err != nil {
		fmt.Println(outputError, err)

		return
	}

	fmt.Println(outputConnectorId, req.ConnectorId.Value())
	fmt.Println("TransactionId:", req.TransactionId.Value())
	// Output:
	// ConnectorId: 1
	// TransactionId: 42
}

// ExampleReq_emptyMeterValue demonstrates the error when MeterValue is
// empty. The spec gives meterValue the cardinality 1..*.
func ExampleReq_emptyMeterValue() {
	_, err := metervalues.Req(metervalues.ReqInput{
		ConnectorId:   exampleConnectorId,
		TransactionId: nil,
		MeterValue:    []types.MeterValue{},
	})

	fmt.Println(errors.Is(err, types.ErrEmptyValue))
	// Output:
	// true
}
