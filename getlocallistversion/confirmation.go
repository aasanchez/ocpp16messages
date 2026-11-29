package getlocallistversion

import types "github.com/aasanchez/ocpp16types"

// ConfFields holds the fields of a GetLocalListVersion.conf message (section
// 6.28). Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// ListVersion is listVersion, integer, 1..1. Spec: "Required. This
	// contains the current version number of the local authorization list in
	// the Charge Point."
	ListVersion types.Integer
}

// Conf is the OCPP 1.6 GetLocalListVersion.conf message, sent by the Charge
// Point to the Central System in response to a GetLocalListVersion.req
// message.
//
// Fields: listVersion ([types.Integer], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.28 GetLocalListVersion.conf.
type Conf struct {
	listVersion types.Integer
}

// NewConf returns the GetLocalListVersion.conf message with the given fields.
// Section 6.28 gives listVersion the type integer with no other rule, so
// NewConf returns no error.
func NewConf(fields ConfFields) Conf {
	return Conf{
		listVersion: fields.ListVersion,
	}
}

// ListVersion returns listVersion (section 6.28): "This contains the current
// version number of the local authorization list in the Charge Point."
func (c Conf) ListVersion() types.Integer {
	return c.listVersion
}
