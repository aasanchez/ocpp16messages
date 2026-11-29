// Package stoptransaction implements the Open Charge Point Protocol (OCPP) 1.6
// StopTransaction message for EV charging.
//
// # Handling Rules
//
// The Charge Point SHALL send StopTransaction.req to the Central System when
// a transaction is stopped. This request MAY include an optional
// TransactionData element containing MeterValues, using the same structure
// as MeterValues.req.
//
// Upon receipt, the Central System SHALL respond with StopTransaction.conf.
//
// # Central System Notes
//
//   - Cannot prevent a transaction from stopping.
//   - MAY provide information about the idTag used to stop the transaction,
//     which SHOULD be used to update the Authorization Cache, if implemented.
//
// # Charge Point Behavior
//
//   - idTag MAY be omitted if the Charge Point itself stops the transaction
//     (e.g., during a reset).
//   - If a transaction ends normally (e.g., EV driver presented idTag),
//     Reason MAY be omitted and assumed "Local"; otherwise, it SHOULD
//     reflect the actual reason.
//   - The Charge Point SHALL unlock the cable (if not permanently attached)
//     as part of normal transaction termination.
//
// # Cable Disconnection Behavior
//
// Controlled by configuration keys:
//   - StopTransactionOnEVSideDisconnect: If true, transaction stops on
//     EV-side disconnect.
//   - UnlockConnectorOnEVSideDisconnect: If true, connector unlocks on
//     EV-side disconnect.
//   - StopTransactionOnEVSideDisconnect = false has priority over
//     UnlockConnectorOnEVSideDisconnect.
//   - Prevents unauthorized energy flow stoppage by unplugging the cable.
//
// # Cache Updates
//
// If Authorization Cache is implemented, the Charge Point SHALL update the
// cache with IdTagInfo from StopTransaction.conf if the idTag is not in
// the Local Authorization List.
//
// # Notes
//
// Central System MAY perform sanity checks on StopTransaction.req, but
// SHALL NOT withhold StopTransaction.conf. Failing to respond triggers
// Charge Point retries according to transaction-related error handling
// rules.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build StopTransaction.req with [NewReq] and [ReqFields]. NewReq returns an
// error if reason is not a value of Reason (section 7.36), or if an item of
// transactionData was not built by types.NewMeterValue. Build
// StopTransaction.conf with [NewConf] and [ConfFields]. NewConf returns an
// error if idTagInfo is present and was not built by types.NewIdTagInfo.
package stoptransaction
