package reservenow

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// Rules of chapter 6 that this file checks.
const (
	// sectionReq is the section of ReserveNow.req in OCPP 1.6.
	sectionReq = "6.37"
	// ruleConnectorId is the spec text of the connectorId rule in section
	// 6.37.
	ruleConnectorId = "integer connectorId >= 0"
)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
)

// ReqInput represents the raw input data for creating a ReserveNow.req message.
// The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: Unique identifier for this reservation.
	ReservationId int
	// Required: The connector to reserve. 0 means reserve any available.
	ConnectorId int
	// Required: The identifier to use for the reservation.
	IdTag string
	// Required: The date and time when the reservation expires (RFC3339).
	ExpiryDate string
	// Optional: The parent identifier to use for authorization.
	ParentIdTag *string
}

// ReqMessage represents an OCPP 1.6 ReserveNow.req message.
type ReqMessage struct {
	ReservationId types.Integer
	ConnectorId   types.Integer
	IdTag         types.CiString20Type
	ExpiryDate    types.DateTime
	ParentIdTag   *types.CiString20Type
}

// Req creates a ReserveNow.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - ReservationId is outside the signed 32-bit range
//   - ConnectorId is outside the signed 32-bit range
//   - ConnectorId is negative (section 6.37: "integer connectorId >= 0")
//   - IdTag exceeds 20 characters
//   - IdTag contains characters that are not printable ASCII
//   - ExpiryDate is not a valid RFC3339 timestamp
//   - ParentIdTag (if provided) exceeds 20 characters
//   - ParentIdTag (if provided) contains characters that are not printable
//     ASCII
func Req(input ReqInput) (ReqMessage, error) {
	var errs []error

	reservationId, err := types.NewInteger(input.ReservationId)
	if err != nil {
		errs = append(errs, fmt.Errorf("reservationId: %w", err))
	}

	connectorId, errs := validateConnectorId(input.ConnectorId, errs)

	idTag, err := types.NewCiString20Type(input.IdTag)
	if err != nil {
		errs = append(errs, fmt.Errorf("idTag: %w", err))
	}

	expiryDate, err := types.NewDateTime(input.ExpiryDate)
	if err != nil {
		errs = append(errs, fmt.Errorf("expiryDate: %w", err))
	}

	var parentIdTag *types.CiString20Type

	if input.ParentIdTag != nil {
		parentIdTag, errs = validateParentIdTag(*input.ParentIdTag, errs)
	}

	if len(errs) > errCountZero {
		return ReqMessage{}, errors.Join(errs...)
	}

	return ReqMessage{
		ReservationId: reservationId,
		ConnectorId:   connectorId,
		IdTag:         idTag,
		ExpiryDate:    expiryDate,
		ParentIdTag:   parentIdTag,
	}, nil
}

// validateParentIdTag validates the optional parentIdTag field.
func validateParentIdTag(
	parentIdTag string,
	errs []error,
) (*types.CiString20Type, []error) {
	val, err := types.NewCiString20Type(parentIdTag)
	if err != nil {
		return nil, append(errs, fmt.Errorf("parentIdTag: %w", err))
	}

	return &val, errs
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
