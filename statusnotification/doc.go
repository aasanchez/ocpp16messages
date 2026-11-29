// Package statusnotification implements the Open Charge Point Protocol
// (OCPP) 1.6 StatusNotification message for EV charging.
//
// # Handling Rules
//
// The Charge Point SHALL send StatusNotification.req to the Central System
// to inform about status changes or errors within the Charge Point.
//
// # Status Changes
//
// The Charge Point MAY send a StatusNotification.req when transitioning
// from a previous status to a new status. Specific status transitions
// determine when notifications are appropriate.
//
// # Status Definitions
//
// The previous "Occupied" status from older OCPP versions is split into:
//   - Preparing
//   - Charging
//   - SuspendedEV
//   - SuspendedEVSE
//   - Finishing
//
// # Notes
//
// "EVSE" terminology is used in StatusNotification instead of "Socket" or
// "Charge Point" for forward compatibility with future OCPP versions.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build StatusNotification.req with [NewReq] and [ReqFields]. NewReq returns
// an error if connectorId is less than 0 (section 6.47), or if errorCode or
// status is not a value of its enumeration (sections 7.6 and 7.7).
// StatusNotification.conf has no fields: build it with [NewConf].
package statusnotification
