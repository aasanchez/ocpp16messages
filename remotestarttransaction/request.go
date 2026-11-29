package remotestarttransaction

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// Rules of chapter 6 that this file checks.
const (
	// sectionReq is the section of RemoteStartTransaction.req in OCPP 1.6.
	sectionReq = "6.33"
	// ruleConnectorId is the spec text of the connectorId rule in section
	// 6.33.
	ruleConnectorId = "connectorId SHALL be > 0"
)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
)

// ReqInput represents the raw input data for creating a
// RemoteStartTransaction.req message.
// The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: The identifier to use for starting the transaction.
	IdTag string
	// Optional: The connector on which to start the transaction.
	// If not provided, the Charge Point will choose an available connector.
	ConnectorId *int
}

// ReqMessage represents an OCPP 1.6 RemoteStartTransaction.req message.
type ReqMessage struct {
	IdTag       types.CiString20Type
	ConnectorId *types.Integer
}

// Req creates a RemoteStartTransaction.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - IdTag exceeds 20 characters
//   - IdTag contains characters that are not printable ASCII
//   - ConnectorId (if provided) is outside the signed 32-bit range
//   - ConnectorId (if provided) is 0 or negative (section 6.33:
//     "connectorId SHALL be > 0")
func Req(input ReqInput) (ReqMessage, error) {
	var errs []error

	idTag, err := types.NewCiString20Type(input.IdTag)
	if err != nil {
		errs = append(errs, fmt.Errorf("idTag: %w", err))
	}

	var connectorId *types.Integer

	if input.ConnectorId != nil {
		connectorId, errs = validateConnectorId(*input.ConnectorId, errs)
	}

	if len(errs) > errCountZero {
		return ReqMessage{}, errors.Join(errs...)
	}

	return ReqMessage{
		IdTag:       idTag,
		ConnectorId: connectorId,
	}, nil
}

// validateConnectorId validates the connectorId field.
func validateConnectorId(
	connectorId int,
	errs []error,
) (*types.Integer, []error) {
	val, err := types.NewInteger(connectorId)
	if err != nil {
		return nil, append(errs, fmt.Errorf("connectorId: %w", err))
	}

	err = check.AboveZero("connectorId", val, ruleConnectorId, sectionReq)
	if err != nil {
		return nil, append(errs, err)
	}

	return &val, errs
}
