// Package getconfiguration implements the Open Charge Point Protocol (OCPP) 1.6
// GetConfiguration message for EV charging.
//
// # Handling Rules
//
// The Central System SHALL request configuration settings from a Charge Point
// by sending GetConfiguration.req.
//
// If the request contains no keys or the keys list is missing, the Charge
// Point SHALL return all configuration settings in GetConfiguration.conf.
//
// If specific keys are requested, the Charge Point SHALL return the
// recognized keys with their values and read-only status. Unrecognized keys
// SHALL be listed in the optional unknown key list element of the response.
//
// The number of keys that can be requested in a single PDU MAY be limited by
// the Charge Point. The maximum number of keys can be retrieved via the
// GetConfigurationMaxKeys configuration key.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each
// field has an accessor with the spec name. An optional field is a pointer,
// and nil means that the message does not have the field. The constructors
// copy pointers and slices, and the accessors return copies.
//
// Build GetConfiguration.req with [NewReq] and [ReqFields], and
// GetConfiguration.conf with [NewConf] and [ConfFields]. Sections 6.23 and
// 6.24 add no rule to the lists, so both constructors return no error. A nil
// list means that the message does not have the field.
package getconfiguration
