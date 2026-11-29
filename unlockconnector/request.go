package unlockconnector

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// Rules of chapter 6 that this file checks.
const (
	// sectionReq is the section of UnlockConnector.req in OCPP 1.6.
	sectionReq = "6.53"
	// ruleConnectorId is the spec text of the connectorId rule in section
	// 6.53.
	ruleConnectorId = "integer connectorId > 0"
)

// ReqInput represents the raw input data for creating an UnlockConnector.req
// message. The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: The identifier of the connector to unlock. Must be > 0.
	ConnectorId int
}

// ReqMessage represents an OCPP 1.6 UnlockConnector.req message.
type ReqMessage struct {
	ConnectorId types.Integer
}

// Req creates an UnlockConnector.req message from the given input.
// It validates all fields and returns an error if:
//   - ConnectorId is outside the signed 32-bit range
//   - ConnectorId is 0 or negative (section 6.53: "integer connectorId > 0")
//
// Note: ConnectorId must be > 0 because connector 0 refers to the Charge Point
// itself, not a physical connector.
func Req(input ReqInput) (ReqMessage, error) {
	connectorId, err := types.NewInteger(input.ConnectorId)
	if err != nil {
		return ReqMessage{}, fmt.Errorf("connectorId: %w", err)
	}

	err = check.AboveZero(
		"connectorId", connectorId, ruleConnectorId, sectionReq,
	)
	if err != nil {
		return ReqMessage{}, err
	}

	return ReqMessage{
		ConnectorId: connectorId,
	}, nil
}
