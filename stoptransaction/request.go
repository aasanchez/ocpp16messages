package stoptransaction

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a StopTransaction.req message (section 6.49).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// IdTag is idTag, IdToken, 0..1. Spec: "Optional. This contains the
	// identifier which requested to stop the charging. It is optional because
	// a Charge Point may terminate charging without the presence of an idTag,
	// e.g. in case of a reset. A Charge Point SHALL send the idTag if known."
	IdTag *types.IdToken
	// MeterStop is meterStop, integer, 1..1. Spec: "Required. This contains
	// the meter value in Wh for the connector at end of the transaction."
	MeterStop types.Integer
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. This contains
	// the date and time on which the transaction is stopped."
	Timestamp types.DateTime
	// TransactionId is transactionId, integer, 1..1. Spec: "Required. This
	// contains the transaction-id as received by the StartTransaction.conf."
	TransactionId types.Integer
	// Reason is reason, Reason, 0..1. Spec: "Optional. This contains the
	// reason why the transaction was stopped. MAY only be omitted when the
	// Reason is "Local"."
	Reason *types.Reason
	// TransactionData is transactionData, MeterValue, 0..*. Spec: "Optional.
	// This contains transaction usage details relevant for billing purposes."
	TransactionData []types.MeterValue
}

// Req is the OCPP 1.6 StopTransaction.req message, sent by the Charge Point to
// the Central System.
//
// Fields: idTag ([types.IdToken], 0..1), meterStop ([types.Integer], 1..1),
// timestamp ([types.DateTime], 1..1), transactionId ([types.Integer], 1..1),
// reason ([types.Reason], 0..1) and transactionData ([types.MeterValue],
// 0..*).
//
// Spec: OCPP 1.6 Edition 2, section 6.49 StopTransaction.req.
type Req struct {
	idTag           *types.IdToken
	meterStop       types.Integer
	timestamp       types.DateTime
	transactionId   types.Integer
	reason          *types.Reason
	transactionData []types.MeterValue
}

// NewReq returns the StopTransaction.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - reason is not nil and is not a value of Reason. The error wraps
//     [types.ErrEmptyValue] for an empty reason and [types.ErrInvalidValue]
//     for any other text.
//   - an item of transactionData was not built by [types.NewMeterValue],
//     such as the zero value types.MeterValue{}. The Field of the error is
//     the path of the field in the item, such as
//     "transactionData[0].sampledValue".
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.OptionalEnum("reason", "Reason", fields.Reason, "7.36"),
		check.MeterValues("transactionData", fields.TransactionData),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		idTag:           clone.Pointer(fields.IdTag),
		meterStop:       fields.MeterStop,
		timestamp:       fields.Timestamp,
		transactionId:   fields.TransactionId,
		reason:          clone.Pointer(fields.Reason),
		transactionData: clone.Slice(fields.TransactionData),
	}, nil
}

// IdTag returns a copy of idTag (section 6.49), or nil when the message has
// none: "This contains the identifier which requested to stop the charging. It
// is optional because a Charge Point may terminate charging without the
// presence of an idTag, e.g. in case of a reset. A Charge Point SHALL send the
// idTag if known."
func (r Req) IdTag() *types.IdToken {
	return clone.Pointer(r.idTag)
}

// MeterStop returns meterStop (section 6.49): "This contains the meter value
// in Wh for the connector at end of the transaction."
func (r Req) MeterStop() types.Integer {
	return r.meterStop
}

// Timestamp returns timestamp (section 6.49): "This contains the date and time
// on which the transaction is stopped."
func (r Req) Timestamp() types.DateTime {
	return r.timestamp
}

// TransactionId returns transactionId (section 6.49): "This contains the
// transaction-id as received by the StartTransaction.conf."
func (r Req) TransactionId() types.Integer {
	return r.transactionId
}

// Reason returns a copy of reason (section 6.49), or nil when the message has
// none: "This contains the reason why the transaction was stopped. MAY only be
// omitted when the Reason is "Local"."
func (r Req) Reason() *types.Reason {
	return clone.Pointer(r.reason)
}

// TransactionData returns a copy of transactionData (section 6.49): "This
// contains transaction usage details relevant for billing purposes." A change
// to the returned slice does not change the message.
func (r Req) TransactionData() []types.MeterValue {
	return clone.Slice(r.transactionData)
}
