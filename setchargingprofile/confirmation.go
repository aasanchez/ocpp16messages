package setchargingprofile

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of SetChargingProfile.conf in OCPP 1.6.
const sectionConf = "6.44"

// ConfFields holds the fields of a SetChargingProfile.conf message (section
// 6.44).
type ConfFields struct {
	// Status is status, ChargingProfileStatus, 1..1. Spec: "Required. Returns
	// whether the Charge Point has been able to process the message
	// successfully. This does not guarantee the schedule will be followed to
	// the letter. There might be other constraints the Charge Point may need
	// to take into account."
	Status types.ChargingProfileStatus
}

// Conf is the OCPP 1.6 SetChargingProfile.conf message, sent by the Charge
// Point to the Central System in response to a SetChargingProfile.req message.
//
// Fields: status ([types.ChargingProfileStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.44 SetChargingProfile.conf.
type Conf struct {
	status types.ChargingProfileStatus
}

// NewConf returns the SetChargingProfile.conf message with the given fields,
// or a [*types.ValidationError] for the Field "status" if status is empty (it
// wraps [types.ErrEmptyValue]) or not a value of ChargingProfileStatus (it
// wraps [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "ChargingProfileStatus", fields.Status, sectionConf, "7.11",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.44): "Returns whether the Charge Point has
// been able to process the message successfully. This does not guarantee the
// schedule will be followed to the letter. There might be other constraints
// the Charge Point may need to take into account."
func (c Conf) Status() types.ChargingProfileStatus {
	return c.status
}
