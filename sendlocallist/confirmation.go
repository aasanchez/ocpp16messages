package sendlocallist

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of SendLocalList.conf in OCPP 1.6.
const sectionConf = "6.42"

// ConfFields holds the fields of a SendLocalList.conf message (section 6.42).
type ConfFields struct {
	// Status is status, UpdateStatus, 1..1. Spec: "Required. This indicates
	// whether the Charge Point has successfully received and applied the
	// update of the local authorization list."
	Status types.UpdateStatus
}

// Conf is the OCPP 1.6 SendLocalList.conf message, sent by the Charge Point to
// the Central System in response to a SendLocalList.req message.
//
// Fields: status ([types.UpdateStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.42 SendLocalList.conf.
type Conf struct {
	status types.UpdateStatus
}

// NewConf returns the SendLocalList.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it wraps
// [types.ErrEmptyValue]) or not a value of UpdateStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "UpdateStatus", fields.Status, sectionConf, "7.47",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.42): "This indicates whether the Charge
// Point has successfully received and applied the update of the local
// authorization list."
func (c Conf) Status() types.UpdateStatus {
	return c.status
}
