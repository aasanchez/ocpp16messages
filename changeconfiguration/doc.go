// Package changeconfiguration implements the Open Charge Point Protocol
// (OCPP) 1.6 ChangeConfiguration message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Charge Point to change configuration
// parameters by sending a ChangeConfiguration.req containing a key-value
// pair, where "key" identifies the configuration setting and "value"
// specifies the new setting.
//
// Upon receipt, the Charge Point SHALL respond with ChangeConfiguration.conf
// indicating whether the configuration change could be applied.
//
// The response status SHALL be set as follows:
//   - Accepted:        Change applied successfully and effective immediately.
//   - RebootRequired:  Change applied successfully but requires a reboot
//     to become effective.
//   - NotSupported:    The specified key is not supported by the Charge Point.
//   - Rejected:        Change was not applied and none of the above statuses
//     apply (e.g. invalid format or out-of-range value).
//
// The content and format of "key" and "value" are not prescribed by OCPP.
//
// If a key represents a CSL (Comma-Separated List), it MAY be accompanied
// by a [KeyName]MaxLength configuration key indicating the maximum number
// of items allowed. If not present, a safe default of one (1) item SHOULD
// be assumed.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build ChangeConfiguration.req with [NewReq] and [ReqFields]. Section 6.9
// adds no rule to key and value, so NewReq returns no error. Build
// ChangeConfiguration.conf with [NewConf] and [ConfFields]. NewConf returns an
// error if status is not a value of ConfigurationStatus (section 7.22).
package changeconfiguration
