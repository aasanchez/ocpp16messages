package changeavailability

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of ChangeAvailability.conf in OCPP 1.6.
const sectionConf = "6.8"

// ConfFields holds the fields of a ChangeAvailability.conf message (section
// 6.8).
type ConfFields struct {
	// Status is status, AvailabilityStatus, 1..1. Spec: "Required. This
	// indicates whether the Charge Point is able to perform the availability
	// change."
	Status types.AvailabilityStatus
}

// Conf is the OCPP 1.6 ChangeAvailability.conf message, sent by the Charge
// Point to the Central System in response to a ChangeAvailability.req message.
//
// Fields: status ([types.AvailabilityStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.8 ChangeAvailability.conf.
type Conf struct {
	status types.AvailabilityStatus
}

// NewConf returns the ChangeAvailability.conf message with the given fields,
// or a [*types.ValidationError] for the Field "status" if status is empty (it
// wraps [types.ErrEmptyValue]) or not a value of AvailabilityStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "AvailabilityStatus", fields.Status, sectionConf, "7.3",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.8): "This indicates whether the Charge
// Point is able to perform the availability change."
func (c Conf) Status() types.AvailabilityStatus {
	return c.status
}
