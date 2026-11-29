// Package heartbeat implements the Open Charge Point Protocol (OCPP) 1.6
// Heartbeat message for EV charging.
//
// # Handling Rules
//
// A Charge Point SHALL send Heartbeat.req messages at a configurable interval
// to inform the Central System that it is still connected.
//
// Upon receipt, the Central System SHALL respond with Heartbeat.conf containing
// its current time. The Charge Point is RECOMMENDED to use this time to
// synchronize its internal clock.
//
// A Charge Point MAY skip sending Heartbeat.req if another PDU has been sent
// within the configured heartbeat interval. The Central System SHOULD assume
// the Charge Point is available whenever any PDU is received.
//
// When using JSON over WebSocket, heartbeats are not mandatory, but at least
// one heartbeat per 24 hours is advised for time synchronization.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Heartbeat.req has no fields: build it with [NewReq]. Build Heartbeat.conf
// with [NewConf] and [ConfFields]. Section 6.30 adds no rule to currentTime,
// so NewConf returns no error.
package heartbeat
