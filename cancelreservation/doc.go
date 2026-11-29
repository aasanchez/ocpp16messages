// Package cancelreservation implements the Open Charge Point Protocol
// (OCPP) 1.6 CancelReservation message for EV charging.
//
// # Handling Rules
//
// To cancel a reservation, the Central System SHALL send a
// CancelReservation.req to the Charge Point.
//
// If the Charge Point has an active reservation matching the provided
// reservationId, it SHALL return status Accepted.
// If no matching reservation exists, it SHALL return status Rejected.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build CancelReservation.req with [NewReq] and [ReqFields]. NewReq returns no
// error, because section 6.5 has no rule for reservationId. Build
// CancelReservation.conf with [NewConf] and [ConfFields]. NewConf returns an
// error if status is not a value of CancelReservationStatus (section 7.5).
package cancelreservation
