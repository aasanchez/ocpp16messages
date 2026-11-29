package getconfiguration

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a GetConfiguration.req message (section
// 6.23). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// Key is key, CiString50Type, 0..*. Spec: "Optional. List of keys for
	// which the configuration value is requested."
	Key []types.CiString50Type
}

// Req is the OCPP 1.6 GetConfiguration.req message, sent by the Central
// System to the Charge Point.
//
// Fields: key ([types.CiString50Type], 0..*).
//
// Spec: OCPP 1.6 Edition 2, section 6.23 GetConfiguration.req.
type Req struct {
	key []types.CiString50Type
}

// NewReq returns the GetConfiguration.req message with the given fields.
// Section 6.23 adds no rule to the rules of CiString50Type (section 7.17),
// so NewReq returns no error. NewReq copies key: a nil key stays nil, and an
// empty key stays empty.
func NewReq(fields ReqFields) Req {
	return Req{key: clone.Slice(fields.Key)}
}

// Key returns a copy of key (section 6.23): "List of keys for which the
// configuration value is requested." A change to the returned slice does not
// change the message.
func (r Req) Key() []types.CiString50Type {
	return clone.Slice(r.key)
}
