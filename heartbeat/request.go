package heartbeat

// Req is the OCPP 1.6 Heartbeat.req message, sent by the Charge Point to the
// Central System. Section 6.29: "No fields are defined."
//
// Spec: OCPP 1.6 Edition 2, section 6.29 Heartbeat.req.
type Req struct{}

// NewReq returns the Heartbeat.req message. The message has no fields, so
// NewReq takes no fields and returns no error.
func NewReq() Req {
	return Req{}
}
