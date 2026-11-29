package unlockconnector

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of UnlockConnector.conf in OCPP 1.6.
const sectionConf = "6.54"

// ConfFields holds the fields of an UnlockConnector.conf message (section
// 6.54).
type ConfFields struct {
	// Status is status, UnlockStatus, 1..1. Spec: "Required. This indicates
	// whether the Charge Point has unlocked the connector."
	Status types.UnlockStatus
}

// Conf is the OCPP 1.6 UnlockConnector.conf message, sent by the Charge Point
// to the Central System in response to an UnlockConnector.req message.
//
// Fields: status ([types.UnlockStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.54 UnlockConnector.conf.
type Conf struct {
	status types.UnlockStatus
}

// NewConf returns the UnlockConnector.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it wraps
// [types.ErrEmptyValue]) or not a value of UnlockStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "UnlockStatus", fields.Status, sectionConf, "7.46",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.54): "This indicates whether the Charge
// Point has unlocked the connector."
func (c Conf) Status() types.UnlockStatus {
	return c.status
}
