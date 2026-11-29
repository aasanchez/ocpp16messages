package updatefirmware

import (
	"errors"
	"fmt"

	types "github.com/aasanchez/ocpp16types"
)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
)

// ReqInput represents the raw input data for creating an UpdateFirmware.req
// message. The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: URI where the Charge Point can retrieve the firmware.
	Location string
	// Required: Date and time after which the Charge Point is allowed to
	// retrieve the firmware (RFC3339 format).
	RetrieveDate string
	// Optional: Number of retries for downloading the firmware.
	Retries *int
	// Optional: Interval (in seconds) between retry attempts.
	RetryInterval *int
}

// ReqMessage represents an OCPP 1.6 UpdateFirmware.req message.
type ReqMessage struct {
	Location      types.CiString255Type
	RetrieveDate  types.DateTime
	Retries       *types.Integer
	RetryInterval *types.Integer
}

// Req creates an UpdateFirmware.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - Location exceeds 255 characters or contains characters that are not
//     printable ASCII
//   - RetrieveDate is not a valid RFC3339 timestamp
//   - Retries (if provided) is outside the signed 32-bit range
//   - RetryInterval (if provided) is outside the signed 32-bit range
func Req(input ReqInput) (ReqMessage, error) {
	var errs []error

	location, err := types.NewCiString255Type(input.Location)
	if err != nil {
		errs = append(errs, fmt.Errorf("location: %w", err))
	}

	retrieveDate, err := types.NewDateTime(input.RetrieveDate)
	if err != nil {
		errs = append(errs, fmt.Errorf("retrieveDate: %w", err))
	}

	retries, err := reqValidateRetries(input.Retries)
	if err != nil {
		errs = append(errs, err)
	}

	retryInterval, err := reqValidateRetryInterval(input.RetryInterval)
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > errCountZero {
		return ReqMessage{}, errors.Join(errs...)
	}

	return ReqMessage{
		Location:      location,
		RetrieveDate:  retrieveDate,
		Retries:       retries,
		RetryInterval: retryInterval,
	}, nil
}

// reqValidateRetries validates the optional retries field.
func reqValidateRetries(retries *int) (*types.Integer, error) {
	if retries == nil {
		return nil, nil //nolint:nilnil // nil is valid for optional field
	}

	r, err := types.NewInteger(*retries)
	if err != nil {
		return nil, fmt.Errorf("retries: %w", err)
	}

	return &r, nil
}

// reqValidateRetryInterval validates the optional retry interval field.
func reqValidateRetryInterval(retryInterval *int) (*types.Integer, error) {
	if retryInterval == nil {
		return nil, nil //nolint:nilnil // nil is valid for optional field
	}

	ri, err := types.NewInteger(*retryInterval)
	if err != nil {
		return nil, fmt.Errorf("retryInterval: %w", err)
	}

	return &ri, nil
}
