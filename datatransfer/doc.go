// Package datatransfer implements the Open Charge Point Protocol (OCPP) 1.6
// DataTransfer message for EV charging.
//
// # Handling Rules
//
// When a Charge Point needs to exchange information with the Central System
// for functionality not covered by OCPP, it SHALL use DataTransfer.req.
//
// The vendorId SHOULD uniquely identify the vendor-specific implementation
// and SHOULD be known to the Central System. It is RECOMMENDED to use a value
// from the reversed DNS namespace corresponding to the vendor’s registered
// primary domain.
//
// The optional messageId MAY be used to identify a specific message or
// implementation.
//
// The length of the data field in both request and response is undefined and
// MUST be agreed upon by the involved parties.
//
// If the recipient does not support the given vendorId, it SHALL return
// status UnknownVendor (the enumeration value UnknownVendorId) and SHALL NOT
// include the data field.
// If a messageId is provided and does not match, the recipient SHALL return
// status UnknownMessageId.
//
// In all other cases, the meaning of status Accepted or Rejected and the usage
// of the data field are defined by vendor-specific agreement.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build DataTransfer.req with [NewReq] and [ReqFields]. Section 6.15 adds no
// rule to its fields, so NewReq returns no error. Build DataTransfer.conf with
// [NewConf] and [ConfFields]. NewConf returns an error if status is not a
// value of DataTransferStatus (section 7.23).
package datatransfer
