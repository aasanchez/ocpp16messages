package cancelreservation

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of CancelReservation.conf in OCPP 1.6.
const sectionConf = "6.6"

// ConfFields holds the fields of a CancelReservation.conf message (section
// 6.6).
type ConfFields struct {
	// Status is status, CancelReservationStatus, 1..1. Spec: "Required. This
	// indicates the success or failure of the cancelling of a reservation by
	// Central System."
	Status types.CancelReservationStatus
}

// Conf is the OCPP 1.6 CancelReservation.conf message, sent by the Charge
// Point to the Central System in response to a CancelReservation.req message.
//
// Fields: status ([types.CancelReservationStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.6 CancelReservation.conf.
type Conf struct {
	status types.CancelReservationStatus
}

// NewConf returns the CancelReservation.conf message with the given fields, or
// a [*types.ValidationError] for the Field "status" if status is empty (it
// wraps [types.ErrEmptyValue]) or not a value of CancelReservationStatus (it
// wraps [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "CancelReservationStatus", fields.Status, sectionConf, "7.5",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.6): "This indicates the success or failure
// of the cancelling of a reservation by Central System."
func (c Conf) Status() types.CancelReservationStatus {
	return c.status
}
