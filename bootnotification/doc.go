// Package bootnotification implements the Open Charge Point Protocol (OCPP) 1.6
// BootNotification message for EV charging.
//
// # Handling Rules
//
// After sending a BootNotification.req, a Charge Point MUST NOT send any
// other requests to the Central System, including previously cached messages.
//
// If the Central System responds with status Accepted, the Charge Point
// SHALL update its heartbeat interval according to the response and SHOULD
// synchronize its internal clock with the Central System time.
//
// If the response status is not Accepted, the interval field defines the
// minimum wait time before retrying BootNotification.req. If the interval
// is zero, the Charge Point MUST choose a retry delay that avoids flooding
// the Central System. A new BootNotification.req MUST NOT be sent earlier
// unless explicitly triggered via TriggerMessage.req.
//
// If the status is Rejected, the Charge Point SHALL NOT send any OCPP
// messages until the retry interval expires. During this time, communication
// may be closed by either side, and the Charge Point SHALL NOT respond to
// Central System initiated messages. The Central System SHOULD NOT initiate
// any messages.
//
// If the status is Pending, the communication channel SHOULD remain open.
// The Central System MAY send requests to retrieve information or change
// configuration, and the Charge Point SHOULD respond. While Pending, the
// Charge Point SHALL NOT initiate requests unless triggered by
// TriggerMessage.req.
//
// While in Pending state, RemoteStartTransaction.req and
// RemoteStopTransaction.req are not allowed.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build BootNotification.req with [NewReq] and [ReqFields]. Section 6.3
// adds no rule to its fields, so NewReq returns no error. Build
// BootNotification.conf with [NewConf] and [ConfFields]. NewConf returns an
// error if status is not a value of RegistrationStatus (section 7.38).
package bootnotification
