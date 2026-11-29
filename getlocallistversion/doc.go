// Package getlocallistversion implements the Open Charge Point Protocol
// (OCPP) 1.6 GetLocalListVersion message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request the version number of the Charge Point's
// Local Authorization List by sending GetLocalListVersion.req.
//
// Upon receipt, the Charge Point SHALL respond with GetLocalListVersion.conf
// containing the version number of its Local Authorization List.
//
// Version numbers have the following meaning:
//   - 0   : The local authorization list is empty.
//   - -1  : The Charge Point does not support Local Authorization Lists.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// GetLocalListVersion.req has no fields (section 6.27): build it with [NewReq],
// which takes no arguments. Build GetLocalListVersion.conf with [NewConf] and
// [ConfFields]. NewConf returns no error: listVersion 0 means that the Local
// Authorization List is empty, and -1 means that the Charge Point does not
// support it (section 5.10).
package getlocallistversion
