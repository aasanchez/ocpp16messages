package getlocallistversion

// Req is the OCPP 1.6 GetLocalListVersion.req message, sent by the Central
// System to the Charge Point. Section 6.27: "No fields are defined."
//
// Spec: OCPP 1.6 Edition 2, section 6.27 GetLocalListVersion.req.
type Req struct{}

// NewReq returns the GetLocalListVersion.req message. The message has no
// fields, so NewReq takes no fields and returns no error.
func NewReq() Req {
	return Req{}
}
