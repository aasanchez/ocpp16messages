// Package sendlocallist implements the Open Charge Point Protocol (OCPP) 1.6
// SendLocalList message for EV charging.
//
// # Handling Rules
//
// The Central System MAY send a Local Authorization List to a Charge Point
// using SendLocalList.req. The list can be:
//   - Full: Replace the current list entirely.
//   - Differential: Apply updates to the existing list.
//
// The request SHALL include:
//   - updateType: Full or Differential.
//   - versionNumber: The version to associate with the local authorization
//     list after the update.
//
// Upon receipt, the Charge Point SHALL respond with SendLocalList.conf
// indicating whether the update was accepted.
//
// If the response status is Failed or VersionMismatch and the updateType
// was Differential, the Central System SHOULD retry by sending the full
// list with updateType set to Full.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build SendLocalList.req with [NewReq] and [ReqFields]. NewReq returns an
// error if listVersion is -1 or 0 (errata v4.0 item 3.52), if updateType is not
// a value of UpdateType (section 7.48), if two items of localAuthorizationList
// have the same idTag (section 6.41), or if updateType is Full and an item has
// no idTagInfo (section 7.1). Build SendLocalList.conf with [NewConf] and
// [ConfFields]. NewConf returns an error if status is not a value of
// UpdateStatus (section 7.47).
package sendlocallist
