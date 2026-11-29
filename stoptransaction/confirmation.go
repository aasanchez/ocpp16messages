package stoptransaction

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// ConfInput represents the raw input data for creating a StopTransaction.conf
// message. The constructor Conf validates all fields automatically.
type ConfInput struct {
	// Optional: AuthorizationStatus value.
	// If provided, indicates the status of the idTag used to stop the
	// transaction. May be absent if no idTag was included in the request.
	Status *string
	// Optional: RFC3339 formatted expiry date for the authorization.
	ExpiryDate *string
	// Optional: Parent ID tag (max 20 chars).
	ParentIdTag *string
}

// ConfMessage represents an OCPP 1.6 StopTransaction.conf message.
type ConfMessage struct {
	IdTagInfo *types.IdTagInfo
}

// confValidation holds validated fields during Conf construction.
type confValidation struct {
	idTagInfo    types.IdTagInfo
	hasIdTagInfo bool
}

// Conf creates a StopTransaction.conf message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// This allows callers to see all validation issues at once rather than one at
// a time. Returns an error if:
//   - Status (if provided) is not a valid AuthorizationStatus value
//   - ExpiryDate (if provided) is not a valid RFC3339 date
//   - ParentIdTag (if provided) exceeds 20 characters or contains invalid chars
//
// Note: IdTagInfo is optional in StopTransaction.conf. If no Status is
// provided, the IdTagInfo field in the response will be nil.
func Conf(input ConfInput) (ConfMessage, error) {
	validated, errs := validateConfInput(input)

	if len(errs) > errCountZero {
		return ConfMessage{IdTagInfo: nil}, errors.Join(errs...)
	}

	if !validated.hasIdTagInfo {
		return ConfMessage{IdTagInfo: nil}, nil
	}

	return ConfMessage{IdTagInfo: &validated.idTagInfo}, nil
}

// validateConfInput validates all fields in ConfInput.
func validateConfInput(input ConfInput) (confValidation, []error) {
	var errs []error

	var validated confValidation

	var expiryDate *types.DateTime
	if input.ExpiryDate != nil {
		expiryDate, errs = validateExpiryDate(*input.ExpiryDate, errs)
	}

	var parentIdTag *types.IdToken
	if input.ParentIdTag != nil {
		parentIdTag, errs = validateParentIdTag(*input.ParentIdTag, errs)
	}

	if input.Status != nil {
		validated.idTagInfo, errs = validateIdTagInfo(
			*input.Status, expiryDate, parentIdTag, errs,
		)
		validated.hasIdTagInfo = true
	}

	return validated, errs
}

// validateIdTagInfo builds the idTagInfo field. expiryDate and parentIdTag
// are nil when the input leaves them out or when they failed their own check.
func validateIdTagInfo(
	status string,
	expiryDate *types.DateTime,
	parentIdTag *types.IdToken,
	errs []error,
) (types.IdTagInfo, []error) {
	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status:      types.AuthorizationStatus(status),
		ExpiryDate:  expiryDate,
		ParentIdTag: parentIdTag,
	})
	if err != nil {
		return types.IdTagInfo{}, append(errs, check.InField("idTagInfo", err))
	}

	return info, errs
}

// validateExpiryDate validates the expiry date string. It returns nil if the
// date is not valid.
func validateExpiryDate(date string, errs []error) (*types.DateTime, []error) {
	expiryDate, err := types.NewDateTime(date)
	if err != nil {
		return nil, append(errs, fmt.Errorf("expiryDate: %w", err))
	}

	return &expiryDate, errs
}

// validateParentIdTag validates the parent ID tag. It returns nil if the tag
// is not valid.
func validateParentIdTag(tag string, errs []error) (*types.IdToken, []error) {
	ciStr, err := types.NewCiString20Type(tag)
	if err != nil {
		return nil, append(errs, fmt.Errorf("parentIdTag: %w", err))
	}

	token := types.NewIdToken(ciStr)

	return &token, errs
}
