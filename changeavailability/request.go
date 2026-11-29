package changeavailability

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of ChangeAvailability.req in OCPP 1.6.
	sectionReq = "6.7"
	// ruleConnectorId is the spec rule of connectorId (section 6.7).
	ruleConnectorId = "integer connectorId >= 0"
)

// ReqFields holds the fields of a ChangeAvailability.req message (section
// 6.7). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec:
	// "Required. The id of the connector for which availability needs to
	// change. Id '0' (zero) is used if the availability of the Charge Point
	// and all its connectors needs to change."
	ConnectorId types.Integer
	// Type is type, AvailabilityType, 1..1. Spec: "Required. This contains
	// the type of availability change that the Charge Point should perform."
	Type types.AvailabilityType
}

// Req is the OCPP 1.6 ChangeAvailability.req message, sent by the Central
// System to the Charge Point.
//
// Fields: connectorId ([types.Integer], 1..1) and type
// ([types.AvailabilityType], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.7 ChangeAvailability.req.
type Req struct {
	connectorId      types.Integer
	availabilityType types.AvailabilityType
}

// NewReq returns the ChangeAvailability.req message with the given fields.
// It returns an error, a join of [*types.ValidationError] values, if:
//   - connectorId is less than 0 (rule "integer connectorId >= 0"). The
//     error wraps [types.ErrInvalidValue].
//   - type is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of AvailabilityType (the error wraps [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.AtLeastZero(
			"connectorId", fields.ConnectorId, ruleConnectorId, sectionReq,
		),
		check.RequiredEnum(
			"type", "AvailabilityType", fields.Type, sectionReq, "7.4",
		),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:      fields.ConnectorId,
		availabilityType: fields.Type,
	}, nil
}

// ConnectorId returns connectorId (section 6.7): "The id of the connector
// for which availability needs to change. Id '0' (zero) is used if the
// availability of the Charge Point and all its connectors needs to change."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// Type returns type (section 6.7): "This contains the type of availability
// change that the Charge Point should perform."
func (r Req) Type() types.AvailabilityType {
	return r.availabilityType
}
