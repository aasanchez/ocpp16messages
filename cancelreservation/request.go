package cancelreservation

import types "github.com/aasanchez/ocpp16types"

// ReqFields holds the fields of a CancelReservation.req message (section 6.5).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ReservationId is reservationId, integer, 1..1. Spec: "Required. Id of
	// the reservation to cancel."
	ReservationId types.Integer
}

// Req is the OCPP 1.6 CancelReservation.req message, sent by the Central
// System to the Charge Point.
//
// Fields: reservationId ([types.Integer], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.5 CancelReservation.req.
type Req struct {
	reservationId types.Integer
}

// NewReq returns the CancelReservation.req message with the given fields.
// Section 6.5 gives reservationId the type integer with no other rule, so
// NewReq returns no error.
func NewReq(fields ReqFields) Req {
	return Req{
		reservationId: fields.ReservationId,
	}
}

// ReservationId returns reservationId (section 6.5): "Id of the reservation to
// cancel."
func (r Req) ReservationId() types.Integer {
	return r.reservationId
}
