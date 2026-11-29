package statusnotification

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// Rules of chapter 6 that this file checks.
const (
	// sectionReq is the section of StatusNotification.req in OCPP 1.6.
	sectionReq = "6.47"
	// ruleConnectorId is the spec text of the connectorId rule in section
	// 6.47.
	ruleConnectorId = "integer connectorId >= 0"
)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
)

// ReqInput represents the raw input data for creating a StatusNotification.req
// message. The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: The id of the connector for which the status is reported.
	// Id 0 (zero) is used for the Charge Point main controller.
	ConnectorId int
	// Required: The error code reported by the Charge Point.
	ErrorCode string
	// Required: The current status of the Charge Point.
	Status string
	// Optional: Additional free format information related to the error.
	Info *string
	// Optional: The time for which the status is reported (RFC3339 format).
	Timestamp *string
	// Optional: Identifies the vendor-specific implementation.
	VendorId *string
	// Optional: Vendor-specific error code.
	VendorErrorCode *string
}

// ReqMessage represents an OCPP 1.6 StatusNotification.req message.
type ReqMessage struct {
	ConnectorId     types.Integer
	ErrorCode       types.ChargePointErrorCode
	Status          types.ChargePointStatus
	Info            *types.CiString50Type
	Timestamp       *types.DateTime
	VendorId        *types.CiString255Type
	VendorErrorCode *types.CiString50Type
}

// reqValidation holds validated fields during Req construction.
type reqValidation struct {
	connectorId     types.Integer
	errorCode       types.ChargePointErrorCode
	status          types.ChargePointStatus
	info            types.CiString50Type
	timestamp       types.DateTime
	vendorId        types.CiString255Type
	vendorErrorCode types.CiString50Type
}

// Req creates a StatusNotification.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - ConnectorId is outside the signed 32-bit range
//   - ConnectorId is negative (section 6.47: "integer connectorId >= 0")
//   - ErrorCode is not a valid ChargePointErrorCode value
//   - Status is not a valid ChargePointStatus value
//   - Info (if provided) exceeds 50 characters or contains invalid chars
//   - Timestamp (if provided) is not a valid RFC3339 date
//   - VendorId (if provided) exceeds 255 characters or contains invalid chars
//   - VendorErrorCode (if provided) exceeds 50 chars or contains invalid chars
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

	// Validate required fields
	validated.connectorId, errs = validateConnectorId(input.ConnectorId, errs)
	validated.errorCode, errs = validateErrorCode(input.ErrorCode, errs)
	validated.status, errs = validateStatus(input.Status, errs)

	// Validate optional fields
	validated, errs = validateOptionalFields(input, validated, errs)

	return validated, errs
}

// validateOptionalFields validates all optional fields in ReqInput.
func validateOptionalFields(
	input ReqInput,
	validated reqValidation,
	errs []error,
) (reqValidation, []error) {
	if input.Info != nil {
		validated.info, errs = validateInfo(*input.Info, errs)
	}

	if input.Timestamp != nil {
		validated.timestamp, errs = validateTimestamp(*input.Timestamp, errs)
	}

	if input.VendorId != nil {
		validated.vendorId, errs = validateVendorId(*input.VendorId, errs)
	}

	if input.VendorErrorCode != nil {
		validated.vendorErrorCode, errs = validateVendorErrorCode(
			*input.VendorErrorCode,
			errs,
		)
	}

	return validated, errs
}

// validateConnectorId validates the connectorId field.
func validateConnectorId(
	connectorId int,
	errs []error,
) (types.Integer, []error) {
	val, err := types.NewInteger(connectorId)
	if err != nil {
		return types.Integer{}, append(errs, fmt.Errorf("connectorId: %w", err))
	}

	err = check.AtLeastZero("connectorId", val, ruleConnectorId, sectionReq)
	if err != nil {
		return types.Integer{}, append(errs, err)
	}

	return val, errs
}

// validateErrorCode validates the errorCode field.
func validateErrorCode(
	errorCode string,
	errs []error,
) (types.ChargePointErrorCode, []error) {
	code := types.ChargePointErrorCode(errorCode)

	if !code.IsValid() {
		return "", append(
			errs, fmt.Errorf("errorCode: %w", types.ErrInvalidValue),
		)
	}

	return code, errs
}

// validateStatus validates the status field.
func validateStatus(
	status string,
	errs []error,
) (types.ChargePointStatus, []error) {
	chargePointStatus := types.ChargePointStatus(status)

	if !chargePointStatus.IsValid() {
		return "", append(errs, fmt.Errorf("status: %w", types.ErrInvalidValue))
	}

	return chargePointStatus, errs
}

// validateInfo validates the info field.
func validateInfo(info string, errs []error) (types.CiString50Type, []error) {
	val, err := types.NewCiString50Type(info)
	if err != nil {
		return types.CiString50Type{}, append(errs, fmt.Errorf("info: %w", err))
	}

	return val, errs
}

// validateTimestamp validates the timestamp field.
func validateTimestamp(
	timestamp string,
	errs []error,
) (types.DateTime, []error) {
	val, err := types.NewDateTime(timestamp)
	if err != nil {
		return types.DateTime{}, append(errs, fmt.Errorf("timestamp: %w", err))
	}

	return val, errs
}

// validateVendorId validates the vendorId field.
func validateVendorId(
	vendorId string,
	errs []error,
) (types.CiString255Type, []error) {
	val, err := types.NewCiString255Type(vendorId)
	if err != nil {
		return types.CiString255Type{}, append(
			errs,
			fmt.Errorf("vendorId: %w", err),
		)
	}

	return val, errs
}

// validateVendorErrorCode validates the vendorErrorCode field.
func validateVendorErrorCode(
	vendorErrorCode string,
	errs []error,
) (types.CiString50Type, []error) {
	val, err := types.NewCiString50Type(vendorErrorCode)
	if err != nil {
		return types.CiString50Type{}, append(
			errs,
			fmt.Errorf("vendorErrorCode: %w", err),
		)
	}

	return val, errs
}

// buildReqMessage constructs the final ReqMessage with validated fields.
func buildReqMessage(input ReqInput, validated reqValidation) ReqMessage {
	msg := ReqMessage{
		ConnectorId:     validated.connectorId,
		ErrorCode:       validated.errorCode,
		Status:          validated.status,
		Info:            nil,
		Timestamp:       nil,
		VendorId:        nil,
		VendorErrorCode: nil,
	}

	if input.Info != nil {
		msg.Info = &validated.info
	}

	if input.Timestamp != nil {
		msg.Timestamp = &validated.timestamp
	}

	if input.VendorId != nil {
		msg.VendorId = &validated.vendorId
	}

	if input.VendorErrorCode != nil {
		msg.VendorErrorCode = &validated.vendorErrorCode
	}

	return msg
}
