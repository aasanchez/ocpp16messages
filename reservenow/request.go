package reservenow

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of ReserveNow.req in OCPP 1.6.
	sectionReq = "6.37"
	// ruleConnectorId is the spec rule of connectorId (section 6.37).
	ruleConnectorId = "integer connectorId >= 0"
)

// ReqFields holds the fields of a ReserveNow.req message (section 6.37). Build
// each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec:
	// "Required. This contains the id of the connector to be reserved. A value
	// of 0 means that the reservation is not for a specific connector."
	ConnectorId types.Integer
	// ExpiryDate is expiryDate, dateTime, 1..1. Spec: "Required. This contains
	// the date and time when the reservation ends."
	ExpiryDate types.DateTime
	// IdTag is idTag, IdToken, 1..1. Spec: "Required. The identifier for which
	// the Charge Point has to reserve a connector."
	IdTag types.IdToken
	// ParentIdTag is parentIdTag, IdToken, 0..1. Spec: "Optional. The parent
	// idTag."
	ParentIdTag *types.IdToken
	// ReservationId is reservationId, integer, 1..1. Spec: "Required. Unique
	// id for this reservation."
	ReservationId types.Integer
}

// Req is the OCPP 1.6 ReserveNow.req message, sent by the Central System to
// the Charge Point.
//
// Fields: connectorId ([types.Integer], 1..1), expiryDate ([types.DateTime],
// 1..1), idTag ([types.IdToken], 1..1), parentIdTag ([types.IdToken], 0..1)
// and reservationId ([types.Integer], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.37 ReserveNow.req.
type Req struct {
	connectorId   types.Integer
	expiryDate    types.DateTime
	idTag         types.IdToken
	parentIdTag   *types.IdToken
	reservationId types.Integer
}

// NewReq returns the ReserveNow.req message with the given fields, or a
// [*types.ValidationError] for the Field "connectorId" that wraps
// [types.ErrInvalidValue] if connectorId is less than 0 (rule "integer
// connectorId >= 0").
func NewReq(fields ReqFields) (Req, error) {
	err := check.AtLeastZero(
		"connectorId", fields.ConnectorId, ruleConnectorId, sectionReq,
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:   fields.ConnectorId,
		expiryDate:    fields.ExpiryDate,
		idTag:         fields.IdTag,
		parentIdTag:   clone.Pointer(fields.ParentIdTag),
		reservationId: fields.ReservationId,
	}, nil
}

// ConnectorId returns connectorId (section 6.37): "This contains the id of the
// connector to be reserved. A value of 0 means that the reservation is not for
// a specific connector."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// ExpiryDate returns expiryDate (section 6.37): "This contains the date and
// time when the reservation ends."
func (r Req) ExpiryDate() types.DateTime {
	return r.expiryDate
}

// IdTag returns idTag (section 6.37): "The identifier for which the Charge
// Point has to reserve a connector."
func (r Req) IdTag() types.IdToken {
	return r.idTag
}

// ParentIdTag returns a copy of parentIdTag (section 6.37), or nil when the
// message has none: "The parent idTag."
func (r Req) ParentIdTag() *types.IdToken {
	return clone.Pointer(r.parentIdTag)
}

// ReservationId returns reservationId (section 6.37): "Unique id for this
// reservation."
func (r Req) ReservationId() types.Integer {
	return r.reservationId
}
