package reset

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of Reset.conf in OCPP 1.6.
const sectionConf = "6.40"

// ConfFields holds the fields of a Reset.conf message (section 6.40).
type ConfFields struct {
	// Status is status, ResetStatus, 1..1. Spec: "Required. This indicates
	// whether the Charge Point is able to perform the reset."
	Status types.ResetStatus
}

// Conf is the OCPP 1.6 Reset.conf message, sent by the Charge Point to the
// Central System in response to a Reset.req message.
//
// Fields: status ([types.ResetStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.40 Reset.conf.
type Conf struct {
	status types.ResetStatus
}

// NewConf returns the Reset.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it wraps
// [types.ErrEmptyValue]) or not a value of ResetStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "ResetStatus", fields.Status, sectionConf, "7.41",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.40): "This indicates whether the Charge
// Point is able to perform the reset."
func (c Conf) Status() types.ResetStatus {
	return c.status
}
