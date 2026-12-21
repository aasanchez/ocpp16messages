//go:build !functional && !integration

package stoptransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const exampleTimestamp = "2025-01-15T10:30:00Z"

// exampleMeterValue builds the MeterValue of the examples: one sampled value
// of 50000 at exampleTimestamp.
func exampleMeterValue() (types.MeterValue, error) {
	timestamp, err := types.NewDateTime(exampleTimestamp)
	if err != nil {
		return types.MeterValue{}, err
	}

	sampledValue, err := types.NewSampledValue(types.SampledValueFields{
		Value:     "50000",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		return types.MeterValue{}, err
	}

	return types.NewMeterValue(types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: []types.SampledValue{sampledValue},
	})
}

// ExampleNewReq builds a StopTransaction.req message with a reason and the
// meter values of the transaction. See exampleMeterValue for how to build a
// MeterValue.
func ExampleNewReq() {
	timestamp, err := types.NewDateTime(exampleTimestamp)
	if err != nil {
		fmt.Println(err)

		return
	}

	const (
		id      = 12345
		meterWh = 50000
	)

	transactionId, err := types.NewInteger(id)
	if err != nil {
		fmt.Println(err)

		return
	}

	meterStop, err := types.NewInteger(meterWh)
	if err != nil {
		fmt.Println(err)

		return
	}

	meterValue, err := exampleMeterValue()
	if err != nil {
		fmt.Println(err)

		return
	}

	reason := types.ReasonEVDisconnected

	req, err := stoptransaction.NewReq(stoptransaction.ReqFields{
		IdTag:           nil,
		MeterStop:       meterStop,
		Timestamp:       timestamp,
		TransactionId:   transactionId,
		Reason:          &reason,
		TransactionData: []types.MeterValue{meterValue},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("transactionId:", req.TransactionId())
	fmt.Println("reason:", *req.Reason())
	fmt.Println("transactionData:", len(req.TransactionData()))
	// Output:
	// transactionId: 12345
	// reason: EVDisconnected
	// transactionData: 1
}

// ExampleNewReq_invalidReason shows the error for a reason that is not a
// value of Reason. Use [types.ParseReason] to turn text into a Reason.
func ExampleNewReq_invalidReason() {
	reason := types.Reason("Unplugged")

	_, err := stoptransaction.NewReq(stoptransaction.ReqFields{
		IdTag:           nil,
		MeterStop:       types.Integer{},
		Timestamp:       types.DateTime{},
		TransactionId:   types.Integer{},
		Reason:          &reason,
		TransactionData: nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field+":", validationErr.Rule)
	}
	// Output:
	// reason: not a value of the Reason enumeration
}
