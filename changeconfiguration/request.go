package changeconfiguration

import types "github.com/aasanchez/ocpp16types"

// ReqFields holds the fields of a ChangeConfiguration.req message (section
// 6.9). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// Key is key, CiString50Type, 1..1. Spec: "Required. The name of the
	// configuration setting to change. See for standard configuration key
	// names and associated values"
	Key types.CiString50Type
	// Value is value, CiString500Type, 1..1. Spec: "Required. The new value
	// as string for the setting. See for standard configuration key names and
	// associated values"
	Value types.CiString500Type
}

// Req is the OCPP 1.6 ChangeConfiguration.req message, sent by the Central
// System to the Charge Point. Section 6.9: "It is RECOMMENDED that the
// content and meaning of the 'key' and 'value' fields is agreed upon between
// Charge Point and Central System."
//
// Fields: key ([types.CiString50Type], 1..1) and value
// ([types.CiString500Type], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.9 ChangeConfiguration.req.
type Req struct {
	key   types.CiString50Type
	value types.CiString500Type
}

// NewReq returns the ChangeConfiguration.req message with the given fields.
// Section 6.9 adds no rule to the rules of CiString50Type and
// CiString500Type (sections 7.17 and 7.19), so NewReq returns no error.
func NewReq(fields ReqFields) Req {
	return Req{key: fields.Key, value: fields.Value}
}

// Key returns key (section 6.9): "The name of the configuration setting to
// change."
func (r Req) Key() types.CiString50Type {
	return r.key
}

// Value returns value (section 6.9): "The new value as string for the
// setting."
func (r Req) Value() types.CiString500Type {
	return r.value
}
