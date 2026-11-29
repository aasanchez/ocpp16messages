// Package clearcache implements the Open Charge Point Protocol (OCPP) 1.6
// ClearCache message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to clear its Authorization
// Cache by sending a ClearCache.req.
//
// Upon receipt of ClearCache.req, the Charge Point SHALL respond with
// ClearCache.conf indicating whether the Authorization Cache was
// successfully cleared.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// ClearCache.req has no fields: build it with [NewReq]. Build
// ClearCache.conf with [NewConf] and [ConfFields]. NewConf returns an error if
// status is not a value of ClearCacheStatus (section 7.20).
package clearcache
