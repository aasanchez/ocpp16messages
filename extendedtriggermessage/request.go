package extendedtriggermessage

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of ExtendedTriggerMessage.req in the Security
	// Whitepaper.
	sectionReq = "Security 5.5"
	// ruleConnectorId is the spec rule of connectorId (section 5.5).
	ruleConnectorId = "integer connectorId > 0"
)

// ReqFields holds the fields of a ExtendedTriggerMessage.req message (Security
// Whitepaper section 5.5). Build each typed field with its constructor in
// ocpp16types.
type ReqFields struct {
	// RequestedMessage is requestedMessage, MessageTriggerEnumType, 1..1. Spec:
	// "Required. Type of the message to be triggered."
	RequestedMessage types.MessageTriggerEnumType
	// ConnectorId is connectorId, integer connectorId > 0, 0..1. Spec:
	// "Optional. Only filled in when request applies to a specific connector."
	// Set it to nil to leave the field absent.
	ConnectorId *types.Integer
}

// Req is the ExtendedTriggerMessage.req message of the OCPP 1.6 Security
// Whitepaper, sent by the Central System to the Charge Point.
//
// Fields: requestedMessage ([types.MessageTriggerEnumType], 1..1) and
// connectorId ([types.Integer], 0..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.5
// ExtendedTriggerMessage.req.
type Req struct {
	requestedMessage types.MessageTriggerEnumType
	connectorId      *types.Integer
}

// NewReq returns the ExtendedTriggerMessage.req message with the given fields.
// It returns an error, a join of [*types.ValidationError] values, if:
//   - requestedMessage is empty (the error wraps [types.ErrEmptyValue]) or not
//     a value of MessageTriggerEnumType (section 6.16; the error wraps
//     [types.ErrInvalidValue]).
//   - connectorId is present and 0 or less (rule "integer connectorId > 0").
//     The error wraps [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.RequiredEnum(
			"requestedMessage",
			"MessageTriggerEnumType",
			fields.RequestedMessage,
			sectionReq,
			"Security 6.16",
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
		"connectorId",
		*connectorId,
		ruleConnectorId,
		sectionReq,
	)
}

// RequestedMessage returns requestedMessage (section 5.5): "Type of the message
// to be triggered."
func (r Req) RequestedMessage() types.MessageTriggerEnumType {
	return r.requestedMessage
}

// ConnectorId returns a copy of connectorId (section 5.5), or nil when the
// message has none: "Only filled in when request applies to a specific
// connector."
func (r Req) ConnectorId() *types.Integer {
	return clone.Pointer(r.connectorId)
}
