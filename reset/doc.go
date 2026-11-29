// Package reset implements the Open Charge Point Protocol (OCPP) 1.6
// Reset message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to reset by sending Reset.req.
// The request can specify a soft or hard reset. The Charge Point SHALL respond
// with Reset.conf indicating whether it will attempt the reset.
//
// # Transaction Handling
//
//   - Before performing any reset, the Charge Point SHALL send
//     StopTransaction.req for ongoing transactions. If StopTransaction.conf
//     is not received, the StopTransaction.req SHALL be queued.
//
// # Soft Reset
//
//   - Gracefully stop ongoing transactions and send StopTransaction.req
//     for each.
//   - Restart application software if possible, otherwise restart the
//     processor/controller.
//
// # Hard Reset
//
//   - Restart all hardware. Graceful stopping of ongoing transactions is
//     not required.
//   - If possible, send StopTransaction.req for previously ongoing
//     transactions after reboot and BootNotification.conf has been accepted.
//   - Use only as a last resort; queued information may be lost.
//
// # Persistent States
//
//   - Certain states, e.g., a connector set to Unavailable, SHALL persist
//     across resets.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build Reset.req with [NewReq] and [ReqFields]. NewReq returns an error if
// type is not a value of ResetType (section 7.42). Build Reset.conf with
// [NewConf] and [ConfFields]. NewConf returns an error if status is not a
// value of ResetStatus (section 7.41).
package reset
