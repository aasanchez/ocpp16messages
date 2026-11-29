package starttransaction

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of StartTransaction.req in OCPP 1.6.
	sectionReq = "6.45"
	// ruleConnectorId is the spec rule of connectorId (section 6.45).
	ruleConnectorId = "integer connectorId > 0"
)

// ReqFields holds the fields of a StartTransaction.req message (section 6.45).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer connectorId > 0, 1..1. Spec:
	// "Required. This identifies which connector of the Charge Point is used."
	ConnectorId types.Integer
	// IdTag is idTag, IdToken, 1..1. Spec: "Required. This contains the
	// identifier for which a transaction has to be started."
	IdTag types.IdToken
	// MeterStart is meterStart, integer, 1..1. Spec: "Required. This contains
	// the meter value in Wh for the connector at start of the transaction."
	MeterStart types.Integer
	// ReservationId is reservationId, integer, 0..1. Spec: "Optional. This
	// contains the id of the reservation that terminates as a result of this
	// transaction."
	ReservationId *types.Integer
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. This contains
	// the date and time on which the transaction is started."
	Timestamp types.DateTime
}

// Req is the OCPP 1.6 StartTransaction.req message, sent by the Charge Point
// to the Central System.
//
// Fields: connectorId ([types.Integer], 1..1), idTag ([types.IdToken], 1..1),
// meterStart ([types.Integer], 1..1), reservationId ([types.Integer], 0..1)
// and timestamp ([types.DateTime], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.45 StartTransaction.req.
type Req struct {
	connectorId   types.Integer
	idTag         types.IdToken
	meterStart    types.Integer
	reservationId *types.Integer
	timestamp     types.DateTime
}

// NewReq returns the StartTransaction.req message with the given fields,
// or a [*types.ValidationError] for the Field "connectorId" that wraps
// [types.ErrInvalidValue] if connectorId is 0 or less (rule "integer
// connectorId > 0").
func NewReq(fields ReqFields) (Req, error) {
	err := check.AboveZero(
		"connectorId", fields.ConnectorId, ruleConnectorId, sectionReq,
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:   fields.ConnectorId,
		idTag:         fields.IdTag,
		meterStart:    fields.MeterStart,
		reservationId: clone.Pointer(fields.ReservationId),
		timestamp:     fields.Timestamp,
	}, nil
}

// ConnectorId returns connectorId (section 6.45): "This identifies which
// connector of the Charge Point is used."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// IdTag returns idTag (section 6.45): "This contains the identifier for which
// a transaction has to be started."
func (r Req) IdTag() types.IdToken {
	return r.idTag
}

// MeterStart returns meterStart (section 6.45): "This contains the meter value
// in Wh for the connector at start of the transaction."
func (r Req) MeterStart() types.Integer {
	return r.meterStart
}

// ReservationId returns a copy of reservationId (section 6.45), or nil when
// the message has none: "This contains the id of the reservation that
// terminates as a result of this transaction."
func (r Req) ReservationId() *types.Integer {
	return clone.Pointer(r.reservationId)
}

// Timestamp returns timestamp (section 6.45): "This contains the date and time
// on which the transaction is started."
func (r Req) Timestamp() types.DateTime {
	return r.timestamp
}
