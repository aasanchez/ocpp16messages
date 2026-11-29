package getconfiguration

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ConfFields holds the fields of a GetConfiguration.conf message (section
// 6.24). Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// ConfigurationKey is configurationKey, KeyValue, 0..*. Spec: "Optional.
	// List of requested or known keys"
	ConfigurationKey []types.KeyValue
	// UnknownKey is unknownKey, CiString50Type, 0..*. Spec: "Optional.
	// Requested keys that are unknown"
	UnknownKey []types.CiString50Type
}

// Conf is the OCPP 1.6 GetConfiguration.conf message, sent by the Charge
// Point to the Central System in response to a GetConfiguration.req
// message.
//
// Fields: configurationKey ([types.KeyValue], 0..*) and unknownKey
// ([types.CiString50Type], 0..*).
//
// Spec: OCPP 1.6 Edition 2, section 6.24 GetConfiguration.conf.
type Conf struct {
	configurationKey []types.KeyValue
	unknownKey       []types.CiString50Type
}

// NewConf returns the GetConfiguration.conf message with the given fields.
// Section 6.24 adds no rule to the rules of KeyValue and CiString50Type
// (sections 7.29 and 7.17), so NewConf returns no error. NewConf copies both
// lists: a nil list stays nil, and an empty list stays empty.
func NewConf(fields ConfFields) Conf {
	return Conf{
		configurationKey: clone.Slice(fields.ConfigurationKey),
		unknownKey:       clone.Slice(fields.UnknownKey),
	}
}

// ConfigurationKey returns a copy of configurationKey (section 6.24): "List
// of requested or known keys" A change to the returned slice does not change
// the message.
func (c Conf) ConfigurationKey() []types.KeyValue {
	return clone.Slice(c.configurationKey)
}

// UnknownKey returns a copy of unknownKey (section 6.24): "Requested keys
// that are unknown" A change to the returned slice does not change the
// message.
func (c Conf) UnknownKey() []types.CiString50Type {
	return clone.Slice(c.unknownKey)
}
