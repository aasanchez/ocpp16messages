package remotestoptransaction

import types "github.com/aasanchez/ocpp16types"

// ReqFields holds the fields of a RemoteStopTransaction.req message (section
// 6.35). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// TransactionId is transactionId, integer, 1..1. Spec: "Required. The
	// identifier of the transaction which Charge Point is requested to stop."
	TransactionId types.Integer
}

// Req is the OCPP 1.6 RemoteStopTransaction.req message, sent by the Central
// System to the Charge Point.
//
// Fields: transactionId ([types.Integer], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.35 RemoteStopTransaction.req.
type Req struct {
	transactionId types.Integer
}

// NewReq returns the RemoteStopTransaction.req message with the given
// fields. Section 6.35 gives transactionId the type integer with no other
// rule, so NewReq returns no error.
func NewReq(fields ReqFields) Req {
	return Req{transactionId: fields.TransactionId}
}

// TransactionId returns transactionId (section 6.35): "The identifier of the
// transaction which Charge Point is requested to stop."
func (r Req) TransactionId() types.Integer {
	return r.transactionId
}
