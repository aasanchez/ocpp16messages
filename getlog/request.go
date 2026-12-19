package getlog

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of GetLog.req in the Security Whitepaper.
	sectionReq = "Security 5.9"
)

// ReqFields holds the fields of a GetLog.req message (Security Whitepaper
// section 5.9). Build each typed field with its constructor in ocpp16types.
type ReqFields struct {
	// LogType is logType, LogEnumType, 1..1. Spec: "Required. This contains the
	// type of log file that the Charge Point should send."
	LogType types.LogEnumType
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this
	// request"
	RequestId types.Integer
	// Retries is retries, integer, 0..1. Spec: "Optional. This specifies how
	// many times the Charge Point must try to upload the log before giving up.
	// If this field is not present, it is left to Charge Point to decide how
	// many times it wants to retry." Set it to nil to leave the field absent.
	Retries *types.Integer
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charge Point to decide how long to wait
	// between attempts." Set it to nil to leave the field absent.
	RetryInterval *types.Integer
	// Log is log, LogParametersType, 1..1. Spec: "Required. This field
	// specifies the requested log and the location to which the log should be
	// sent."
	Log types.LogParametersType
}

// Req is the GetLog.req message of the OCPP 1.6 Security Whitepaper, sent by
// the Central System to the Charge Point.
//
// Fields: logType ([types.LogEnumType], 1..1), requestId ([types.Integer],
// 1..1), retries ([types.Integer], 0..1), retryInterval ([types.Integer], 0..1)
// and log ([types.LogParametersType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.9 GetLog.req.
type Req struct {
	logType       types.LogEnumType
	requestId     types.Integer
	retries       *types.Integer
	retryInterval *types.Integer
	log           types.LogParametersType
}

// NewReq returns the GetLog.req message with the given fields. It returns an
// error, a join of [*types.ValidationError] values, if:
//   - logType is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of LogEnumType (section 6.13; the error wraps [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"logType",
		"LogEnumType",
		fields.LogType,
		sectionReq,
		"Security 6.13",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		logType:       fields.LogType,
		requestId:     fields.RequestId,
		retries:       clone.Pointer(fields.Retries),
		retryInterval: clone.Pointer(fields.RetryInterval),
		log:           fields.Log,
	}, nil
}

// LogType returns logType (section 5.9): "This contains the type of log file
// that the Charge Point should send."
func (r Req) LogType() types.LogEnumType {
	return r.logType
}

// RequestId returns requestId (section 5.9): "The Id of this request"
func (r Req) RequestId() types.Integer {
	return r.requestId
}

// Retries returns a copy of retries (section 5.9), or nil when the message has
// none: "This specifies how many times the Charge Point must try to upload the
// log before giving up. If this field is not present, it is left to Charge
// Point to decide how many times it wants to retry."
func (r Req) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetryInterval returns a copy of retryInterval (section 5.9), or nil when the
// message has none: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charge Point to decide
// how long to wait between attempts."
func (r Req) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// Log returns log (section 5.9): "This field specifies the requested log and
// the location to which the log should be sent."
func (r Req) Log() types.LogParametersType {
	return r.log
}
