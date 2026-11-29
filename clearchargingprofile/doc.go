// Package clearchargingprofile implements the Open Charge Point Protocol
// (OCPP) 1.6 ClearChargingProfile message for EV charging.
//
// # Handling Rules
//
// To clear one or more previously configured charging profiles, the
// Central System SHALL send a ClearChargingProfile.req to the Charge Point.
//
// The Charge Point SHALL respond with ClearChargingProfile.conf indicating
// whether the request was successfully processed.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build ClearChargingProfile.req with [NewReq] and [ReqFields]. NewReq returns
// an error if chargingProfilePurpose is present and not a value of
// ChargingProfilePurposeType (section 7.10). Build ClearChargingProfile.conf
// with [NewConf] and [ConfFields]. NewConf returns an error if status is not a
// value of ClearChargingProfileStatus (section 7.21).
package clearchargingprofile
