package logstatusnotification

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of LogStatusNotification.req in the Security
	// Whitepaper.
	sectionReq = "Security 5.13"
)

// ReqFields holds the fields of a LogStatusNotification.req message (Security
// Whitepaper section 5.13). Build each typed field with its constructor in
// ocpp16types.
type ReqFields struct {
	// Status is status, UploadLogStatusEnumType, 1..1. Spec: "Required. This
	// contains the status of the log upload."
	Status types.UploadLogStatusEnumType
	// RequestId is requestId, integer, 0..1. Spec: "Optional. The request id
	// that was provided in the GetLog.req that started this log upload." Set it
	// to nil to leave the field absent.
	RequestId *types.Integer
}

// Req is the LogStatusNotification.req message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System.
//
// Fields: status ([types.UploadLogStatusEnumType], 1..1) and requestId
// ([types.Integer], 0..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.13
// LogStatusNotification.req.
type Req struct {
	status    types.UploadLogStatusEnumType
	requestId *types.Integer
}

// NewReq returns the LogStatusNotification.req message with the given fields.
// It returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of UploadLogStatusEnumType (section 6.19; the error wraps
//     [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"status",
		"UploadLogStatusEnumType",
		fields.Status,
		sectionReq,
		"Security 6.19",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		status:    fields.Status,
		requestId: clone.Pointer(fields.RequestId),
	}, nil
}

// Status returns status (section 5.13): "This contains the status of the log
// upload."
func (r Req) Status() types.UploadLogStatusEnumType {
	return r.status
}

// RequestId returns a copy of requestId (section 5.13), or nil when the message
// has none: "The request id that was provided in the GetLog.req that started
// this log upload."
func (r Req) RequestId() *types.Integer {
	return clone.Pointer(r.requestId)
}
