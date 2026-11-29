package reservenow

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of ReserveNow.conf in OCPP 1.6.
const sectionConf = "6.38"

// ConfFields holds the fields of a ReserveNow.conf message (section 6.38).
type ConfFields struct {
	// Status is status, ReservationStatus, 1..1. Spec: "Required. This
	// indicates the success or failure of the reservation."
	Status types.ReservationStatus
}

// Conf is the OCPP 1.6 ReserveNow.conf message, sent by the Charge Point to
// the Central System in response to a ReserveNow.req message.
//
// Fields: status ([types.ReservationStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.38 ReserveNow.conf.
type Conf struct {
	status types.ReservationStatus
}

// NewConf returns the ReserveNow.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it wraps
// [types.ErrEmptyValue]) or not a value of ReservationStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "ReservationStatus", fields.Status, sectionConf, "7.40",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.38): "This indicates the success or failure
// of the reservation."
func (c Conf) Status() types.ReservationStatus {
	return c.status
}
