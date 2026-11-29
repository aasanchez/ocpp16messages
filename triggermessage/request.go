package triggermessage

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of TriggerMessage.req in OCPP 1.6.
	sectionReq = "6.51"
	// ruleConnectorId is the spec rule of connectorId (section 6.51).
	ruleConnectorId = "integer connectorId > 0"
)

// ReqFields holds the fields of a TriggerMessage.req message (section 6.51).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// RequestedMessage is requestedMessage, MessageTrigger, 1..1. Spec:
	// "Required."
	RequestedMessage types.MessageTrigger
	// ConnectorId is connectorId, integer connectorId > 0, 0..1. Spec:
	// "Optional. Only filled in when request applies to a specific connector."
	ConnectorId *types.Integer
}

// Req is the OCPP 1.6 TriggerMessage.req message, sent by the Central System
// to the Charge Point.
//
// Fields: requestedMessage ([types.MessageTrigger], 1..1) and connectorId
// ([types.Integer], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.51 TriggerMessage.req.
type Req struct {
	requestedMessage types.MessageTrigger
	connectorId      *types.Integer
}

// NewReq returns the TriggerMessage.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - requestedMessage is empty (the error wraps [types.ErrEmptyValue]) or
//     not a value of MessageTrigger (the error wraps
//     [types.ErrInvalidValue]).
//   - connectorId is present and 0 or less (rule "integer connectorId >
//     0"). The error wraps [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.RequiredEnum(
			"requestedMessage", "MessageTrigger", fields.RequestedMessage,
			sectionReq, "7.32",
		),
		checkConnectorId(fields.ConnectorId),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		requestedMessage: fields.RequestedMessage,
		connectorId:      clone.Pointer(fields.ConnectorId),
	}, nil
}

// checkConnectorId checks the rule "integer connectorId > 0" when the message
// has a connectorId.
func checkConnectorId(connectorId *types.Integer) error {
	if connectorId == nil {
		return nil
	}

	return check.AboveZero(
		"connectorId", *connectorId, ruleConnectorId, sectionReq,
	)
}

// RequestedMessage returns requestedMessage (section 6.51), the message that
// the Central System asks the Charge Point to send. The spec gives the field
// no other description.
func (r Req) RequestedMessage() types.MessageTrigger {
	return r.requestedMessage
}

// ConnectorId returns a copy of connectorId (section 6.51), or nil when the
// message has none: "Only filled in when request applies to a specific
// connector."
func (r Req) ConnectorId() *types.Integer {
	return clone.Pointer(r.connectorId)
}
