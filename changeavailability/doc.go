// Package changeavailability implements the Open Charge Point Protocol
// (OCPP) 1.6 ChangeAvailability message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to change its availability
// by sending a ChangeAvailability.req.
//
// A Charge Point is considered Available when it is charging or ready to
// charge, and Unavailable when it does not allow any charging.
//
// Upon receiving ChangeAvailability.req, the Charge Point SHALL respond
// with ChangeAvailability.conf indicating whether the requested change
// can be applied.
//
// If a transaction is in progress, the Charge Point SHALL respond with
// status Scheduled, indicating the change will occur after the
// transaction has finished.
//
// If the requested availability matches the current state, the Charge
// Point SHALL respond with status Accepted.
//
// Once the availability change has taken effect, the Charge Point SHALL
// notify the Central System by sending StatusNotification.req.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build ChangeAvailability.req with [NewReq] and [ReqFields]. NewReq returns
// an error if connectorId is less than 0 (section 6.7) or if type is not a
// value of AvailabilityType (section 7.4). Build ChangeAvailability.conf with
// [NewConf] and [ConfFields]. NewConf returns an error if status is not a
// value of AvailabilityStatus (section 7.3).
package changeavailability
