// Package unlockconnector implements the Open Charge Point Protocol (OCPP) 1.6
// UnlockConnector message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to unlock a connector using
// UnlockConnector.req. This is intended to assist EV drivers who cannot unplug
// the cable due to a connector or cable retention malfunction.
//
// # Purpose
//
//   - Allows a CPO operator to manually trigger the unlock in case of a
//     connector malfunction, enabling the EV driver to remove the cable.
//   - SHOULD NOT be used to remotely stop a running transaction; use
//     RemoteStopTransaction for that purpose.
//
// # Charge Point Behavior
//
//   - Upon receipt of UnlockConnector.req, the Charge Point SHALL respond
//     with UnlockConnector.conf indicating whether it successfully unlocked
//     the connector.
//   - If a transaction is in progress on the connector, the Charge Point
//     SHALL finish the transaction first, as per StopTransaction rules.
//
// # Notes
//
//   - UnlockConnector.req only affects the cable retention lock on the
//     connector. It does not unlock a connector access door or other
//     enclosure.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build UnlockConnector.req with [NewReq] and [ReqFields]. NewReq returns an
// error if connectorId is not more than 0 (section 6.53). Build
// UnlockConnector.conf with [NewConf] and [ConfFields]. NewConf returns an
// error if status is not a value of UnlockStatus (section 7.46).
package unlockconnector
