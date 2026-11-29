package metervalues

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of MeterValues.req in OCPP 1.6.
	sectionReq = "6.31"
	// ruleConnectorId is the spec rule of connectorId (section 6.31).
	ruleConnectorId = "integer connectorId >= 0"
	// ruleMeterValue is the spec text of meterValue (section 6.31).
	ruleMeterValue = "Required. The sampled meter values with timestamps."
)

// ReqFields holds the fields of a MeterValues.req message (section 6.31).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec:
	// "Required. This contains a number (>0) designating a connector of the
	// Charge Point.‘0’ (zero) is used to designate the main powermeter."
	ConnectorId types.Integer
	// TransactionId is transactionId, integer, 0..1. Spec: "Optional. The
	// transaction to which these meter samples are related."
	TransactionId *types.Integer
	// MeterValue is meterValue, MeterValue, 1..*. Spec: "Required. The sampled
	// meter values with timestamps."
	MeterValue []types.MeterValue
}

// Req is the OCPP 1.6 MeterValues.req message, sent by the Charge Point to the
// Central System.
//
// Fields: connectorId ([types.Integer], 1..1), transactionId ([types.Integer],
// 0..1) and meterValue ([types.MeterValue], 1..*).
//
// Spec: OCPP 1.6 Edition 2, section 6.31 MeterValues.req.
type Req struct {
	connectorId   types.Integer
	transactionId *types.Integer
	meterValue    []types.MeterValue
}

// NewReq returns the MeterValues.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - connectorId is less than 0 (rule "integer connectorId >= 0"). The
//     error wraps [types.ErrInvalidValue].
//   - meterValue is empty (cardinality 1..*). The error wraps
//     [types.ErrEmptyValue].
//   - an item of meterValue was not built by [types.NewMeterValue], such as
//     the zero value types.MeterValue{}. The Field of the error is the path
//     of the field in the item, such as "meterValue[0].sampledValue".
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.AtLeastZero(
			"connectorId", fields.ConnectorId, ruleConnectorId, sectionReq,
		),
		check.RequiredList(
			"meterValue", "MeterValue", len(fields.MeterValue),
			ruleMeterValue, sectionReq,
		),
		check.MeterValues("meterValue", fields.MeterValue),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:   fields.ConnectorId,
		transactionId: clone.Pointer(fields.TransactionId),
		meterValue:    clone.Slice(fields.MeterValue),
	}, nil
}

// ConnectorId returns connectorId (section 6.31): "This contains a number (>0)
// designating a connector of the Charge Point.‘0’ (zero) is used to designate
// the main powermeter."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// TransactionId returns a copy of transactionId (section 6.31), or nil when
// the message has none: "The transaction to which these meter samples are
// related."
func (r Req) TransactionId() *types.Integer {
	return clone.Pointer(r.transactionId)
}

// MeterValue returns a copy of meterValue (section 6.31): "The sampled meter
// values with timestamps." A change to the returned slice does not change the
// message.
func (r Req) MeterValue() []types.MeterValue {
	return clone.Slice(r.meterValue)
}
