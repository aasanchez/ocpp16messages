package changeavailability

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// Rules of chapter 6 that this file checks.
const (
	// sectionReq is the section of ChangeAvailability.req in OCPP 1.6.
	sectionReq = "6.7"
	// ruleConnectorId is the spec text of the connectorId rule in section
	// 6.7.
	ruleConnectorId = "integer connectorId >= 0"
)

// ReqInput represents the raw input data for creating a ChangeAvailability.req
// message. The constructor Req validates all fields automatically.
type ReqInput struct {
	ConnectorId int    // Required: Connector ID (0 = entire Charge Point)
	Type        string // Required: "Inoperative" or "Operative"
}

// ReqMessage represents an OCPP 1.6 ChangeAvailability.req message.
type ReqMessage struct {
	ConnectorId types.Integer
	Type        types.AvailabilityType
}

// Req creates a ChangeAvailability.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - ConnectorId is outside the signed 32-bit range
//   - ConnectorId is negative (section 6.7: "integer connectorId >= 0")
//   - Type is not a valid AvailabilityType value
func Req(input ReqInput) (ReqMessage, error) {
	var errs []error

	connectorId, errs := validateConnectorId(input.ConnectorId, errs)

	availabilityType := types.AvailabilityType(input.Type)
	if !availabilityType.IsValid() {
		errs = append(errs, fmt.Errorf("type: %w", types.ErrInvalidValue))
	}

	if errs != nil {
		return ReqMessage{}, errors.Join(errs...)
	}

	return ReqMessage{
		ConnectorId: connectorId,
		Type:        availabilityType,
	}, nil
}

// validateConnectorId checks the connectorId field: an integer in the signed
// 32-bit range, and the chapter 6 rule "integer connectorId >= 0".
func validateConnectorId(value int, errs []error) (types.Integer, []error) {
	connectorId, err := types.NewInteger(value)
	if err != nil {
		return types.Integer{}, append(errs, fmt.Errorf("connectorId: %w", err))
	}

	err = check.AtLeastZero(
		"connectorId", connectorId, ruleConnectorId, sectionReq,
	)
	if err != nil {
		return types.Integer{}, append(errs, err)
	}

	return connectorId, errs
}
