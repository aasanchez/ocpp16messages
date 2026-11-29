package triggermessage

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// Rules of chapter 6 that this file checks.
const (
	// sectionReq is the section of TriggerMessage.req in OCPP 1.6.
	sectionReq = "6.51"
	// ruleConnectorId is the spec text of the connectorId rule in section
	// 6.51.
	ruleConnectorId = "integer connectorId > 0"
)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
)

// ReqInput represents the raw input data for creating a TriggerMessage.req
// message. The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: The type of message to trigger.
	RequestedMessage string
	// Optional: The id of the connector for which the message applies.
	// If absent, applies to the Charge Point as a whole.
	ConnectorId *int
}

// ReqMessage represents an OCPP 1.6 TriggerMessage.req message.
type ReqMessage struct {
	RequestedMessage types.MessageTrigger
	ConnectorId      *types.Integer
}

// reqValidation holds validated fields during Req construction.
type reqValidation struct {
	requestedMessage types.MessageTrigger
	connectorId      types.Integer
}

// Req creates a TriggerMessage.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - RequestedMessage is not a valid MessageTrigger value
//   - ConnectorId (if provided) is outside the signed 32-bit range
//   - ConnectorId (if provided) is 0 or negative (section 6.51:
//     "integer connectorId > 0")
func Req(input ReqInput) (ReqMessage, error) {
	validated, errs := validateReqInput(input)

	if len(errs) > errCountZero {
		return ReqMessage{}, errors.Join(errs...)
	}

	return buildReqMessage(input, validated), nil
}

// validateReqInput validates all fields in ReqInput and returns validated
// values along with any errors.
func validateReqInput(input ReqInput) (reqValidation, []error) {
	var errs []error

	var validated reqValidation

	// Validate required field
	validated.requestedMessage, errs = validateRequestedMessage(
		input.RequestedMessage,
		errs,
	)

	// Validate optional field
	if input.ConnectorId != nil {
		validated.connectorId, errs = validateConnectorId(
			*input.ConnectorId,
			errs,
		)
	}

	return validated, errs
}

// validateRequestedMessage validates the requestedMessage field.
func validateRequestedMessage(
	requestedMessage string,
	errs []error,
) (types.MessageTrigger, []error) {
	messageTrigger := types.MessageTrigger(requestedMessage)

	if !messageTrigger.IsValid() {
		return "", append(
			errs,
			fmt.Errorf("requestedMessage: %w", types.ErrInvalidValue),
		)
	}

	return messageTrigger, errs
}

// validateConnectorId validates the connectorId field.
func validateConnectorId(
	connectorId int, errs []error,
) (types.Integer, []error) {
	val, err := types.NewInteger(connectorId)
	if err != nil {
		return types.Integer{}, append(errs, fmt.Errorf("connectorId: %w", err))
	}

	err = check.AboveZero("connectorId", val, ruleConnectorId, sectionReq)
	if err != nil {
		return types.Integer{}, append(errs, err)
	}

	return val, errs
}

// buildReqMessage constructs the final ReqMessage with validated fields.
func buildReqMessage(input ReqInput, validated reqValidation) ReqMessage {
	msg := ReqMessage{
		RequestedMessage: validated.requestedMessage,
		ConnectorId:      nil,
	}

	if input.ConnectorId != nil {
		msg.ConnectorId = &validated.connectorId
	}

	return msg
}
