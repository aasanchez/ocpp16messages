package unlockconnector

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of UnlockConnector.req in OCPP 1.6.
	sectionReq = "6.53"
	// ruleConnectorId is the spec rule of connectorId (section 6.53).
	ruleConnectorId = "integer connectorId > 0"
)

// ReqFields holds the fields of an UnlockConnector.req message (section
// 6.53). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer connectorId > 0, 1..1. Spec:
	// "Required. This contains the identifier of the connector to be
	// unlocked."
	ConnectorId types.Integer
}

// Req is the OCPP 1.6 UnlockConnector.req message, sent by the Central
// System to the Charge Point.
//
// Fields: connectorId ([types.Integer], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.53 UnlockConnector.req.
type Req struct {
	connectorId types.Integer
}

// NewReq returns the UnlockConnector.req message with the given fields, or a
// [*types.ValidationError] for the Field "connectorId" that wraps
// [types.ErrInvalidValue] if connectorId is 0 or less (rule "integer
// connectorId > 0").
func NewReq(fields ReqFields) (Req, error) {
	err := check.AboveZero(
		"connectorId", fields.ConnectorId, ruleConnectorId, sectionReq,
	)
	if err != nil {
		return Req{}, err
	}

	return Req{connectorId: fields.ConnectorId}, nil
}

// ConnectorId returns connectorId (section 6.53): "This contains the
// identifier of the connector to be unlocked."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}
