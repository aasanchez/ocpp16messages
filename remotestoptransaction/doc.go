// Package remotestoptransaction implements the Open Charge Point Protocol
// (OCPP) 1.6 RemoteStopTransaction message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to stop an ongoing transaction
// by sending RemoteStopTransaction.req. This is equivalent to a local action
// at the Charge Point to stop the transaction.
//
// Upon stopping the transaction, the Charge Point SHALL:
//   - Send StopTransaction.req to the Central System.
//   - Unlock the connector, if applicable.
//
// # Typical Use Cases
//
//   - Allow a CPO operator to assist an EV driver who has difficulty
//     stopping a transaction.
//   - Enable mobile apps to control the transaction via the Central System.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build RemoteStopTransaction.req with [NewReq] and [ReqFields]. Section 6.35
// adds no rule to transactionId, so NewReq returns no error. Build
// RemoteStopTransaction.conf with [NewConf] and [ConfFields]. NewConf returns
// an error if status is not a value of RemoteStartStopStatus (section 7.39).
package remotestoptransaction
