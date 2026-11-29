package clearchargingprofile

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of ClearChargingProfile.conf in OCPP 1.6.
const sectionConf = "6.14"

// ConfFields holds the fields of a ClearChargingProfile.conf message (section
// 6.14).
type ConfFields struct {
	// Status is status, ClearChargingProfileStatus, 1..1. Spec: "Required.
	// Indicates if the Charge Point was able to execute the request."
	Status types.ClearChargingProfileStatus
}

// Conf is the OCPP 1.6 ClearChargingProfile.conf message, sent by the Charge
// Point to the Central System in response to a ClearChargingProfile.req
// message.
//
// Fields: status ([types.ClearChargingProfileStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.14 ClearChargingProfile.conf.
type Conf struct {
	status types.ClearChargingProfileStatus
}

// NewConf returns the ClearChargingProfile.conf message with the given fields,
// or a [*types.ValidationError] for the Field "status" if status is empty (it
// wraps [types.ErrEmptyValue]) or not a value of ClearChargingProfileStatus
// (it wraps [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "ClearChargingProfileStatus", fields.Status, sectionConf,
		"7.21",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.14): "Indicates if the Charge Point was
// able to execute the request."
func (c Conf) Status() types.ClearChargingProfileStatus {
	return c.status
}
