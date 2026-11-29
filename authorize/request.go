package authorize

import types "github.com/aasanchez/ocpp16types"

// ReqFields holds the fields of an Authorize.req message (section 6.1).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// IdTag is idTag, IdToken, 1..1. Spec: "Required. This contains the
	// identifier that needs to be authorized."
	IdTag types.IdToken
}

// Req is the OCPP 1.6 Authorize.req message, sent by the Charge Point to
// the Central System.
//
// Fields: idTag ([types.IdToken], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.1 Authorize.req.
type Req struct {
	idTag types.IdToken
}

// NewReq returns the Authorize.req message with the given fields. Section
// 6.1 adds no rule to the rules of IdToken (section 7.28), so NewReq returns
// no error.
func NewReq(fields ReqFields) Req {
	return Req{idTag: fields.IdTag}
}

// IdTag returns idTag (section 6.1): "This contains the identifier that
// needs to be authorized."
func (r Req) IdTag() types.IdToken {
	return r.idTag
}
