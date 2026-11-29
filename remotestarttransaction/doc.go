// Package remotestarttransaction implements the Open Charge Point Protocol
// (OCPP) 1.6 RemoteStartTransaction message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to start a transaction by
// sending RemoteStartTransaction.req. The Charge Point SHALL respond with
// RemoteStartTransaction.conf, indicating whether it accepts the request and
// will attempt to start a transaction.
//
// Behavior depends on the AuthorizeRemoteTxRequests configuration key:
//   - true: The Charge Point SHALL attempt to authorize the idTag using the
//     Local Authorization List, Authorization Cache, or Authorize.req. The
//     transaction will only start after authorization.
//   - false: The Charge Point SHALL attempt to start the transaction
//     immediately. Authorization will be checked when processing the
//     StartTransaction.req sent to the Central System.
//
// # Typical Use Cases
//
//   - Allow a CPO operator to assist an EV driver in starting a transaction.
//   - Enable mobile apps to control charging transactions via the Central
//     System.
//   - Enable SMS-based control of charging transactions.
//
// # Requirements for RemoteStartTransaction.req
//
//   - idTag: Mandatory. Used by the Charge Point to start the transaction
//     and send StartTransaction.req to the Central System.
//   - connectorId: Optional. If provided, the transaction starts on the
//     specified connector. If omitted, the Charge Point chooses the
//     connector. A Charge Point MAY reject requests without a connectorId.
//   - ChargingProfile: Optional. If provided and supported, SHALL be applied
//     with purpose set to TxProfile. Unsupported profiles SHOULD be ignored.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build RemoteStartTransaction.req with [NewReq] and [ReqFields]. NewReq
// returns an error if connectorId is present and not more than 0, or if
// chargingProfile is present and its chargingProfilePurpose is not TxProfile
// (section 6.33). Build RemoteStartTransaction.conf with [NewConf] and
// [ConfFields]. NewConf returns an error if status is not a value of
// RemoteStartStopStatus (section 7.39).
package remotestarttransaction
