package getdiagnostics

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a GetDiagnostics.req message (section 6.25).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// Location is location, anyURI, 1..1. Spec: "Required. This contains the
	// location (directory) where the diagnostics file shall be uploaded to."
	Location string
	// Retries is retries, integer, 0..1. Spec: "Optional. This specifies how
	// many times Charge Point must try to upload the diagnostics before giving
	// up. If this field is not present, it is left to Charge Point to decide
	// how many times it wants to retry."
	Retries *types.Integer
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charge Point to decide how long to wait
	// between attempts."
	RetryInterval *types.Integer
	// StartTime is startTime, dateTime, 0..1. Spec: "Optional. This contains
	// the date and time of the oldest logging information to include in the
	// diagnostics."
	StartTime *types.DateTime
	// StopTime is stopTime, dateTime, 0..1. Spec: "Optional. This contains the
	// date and time of the latest logging information to include in the
	// diagnostics."
	StopTime *types.DateTime
}

// Req is the OCPP 1.6 GetDiagnostics.req message, sent by the Central System
// to the Charge Point.
//
// Fields: location (anyURI, 1..1), retries ([types.Integer], 0..1),
// retryInterval ([types.Integer], 0..1), startTime ([types.DateTime], 0..1)
// and stopTime ([types.DateTime], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.25 GetDiagnostics.req.
type Req struct {
	location      string
	retries       *types.Integer
	retryInterval *types.Integer
	startTime     *types.DateTime
	stopTime      *types.DateTime
}

// NewReq returns the GetDiagnostics.req message with the given fields. Section
// 6.25 adds no rule to its fields; location is an anyURI, which this package
// holds as text and does not check, so NewReq returns no error.
func NewReq(fields ReqFields) Req {
	return Req{
		location:      fields.Location,
		retries:       clone.Pointer(fields.Retries),
		retryInterval: clone.Pointer(fields.RetryInterval),
		startTime:     clone.Pointer(fields.StartTime),
		stopTime:      clone.Pointer(fields.StopTime),
	}
}

// Location returns location (section 6.25): "This contains the location
// (directory) where the diagnostics file shall be uploaded to."
func (r Req) Location() string {
	return r.location
}

// Retries returns a copy of retries (section 6.25), or nil when the message
// has none: "This specifies how many times Charge Point must try to upload the
// diagnostics before giving up. If this field is not present, it is left to
// Charge Point to decide how many times it wants to retry."
func (r Req) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetryInterval returns a copy of retryInterval (section 6.25), or nil when
// the message has none: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charge Point to
// decide how long to wait between attempts."
func (r Req) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// StartTime returns a copy of startTime (section 6.25), or nil when the
// message has none: "This contains the date and time of the oldest logging
// information to include in the diagnostics."
func (r Req) StartTime() *types.DateTime {
	return clone.Pointer(r.startTime)
}

// StopTime returns a copy of stopTime (section 6.25), or nil when the message
// has none: "This contains the date and time of the latest logging information
// to include in the diagnostics."
func (r Req) StopTime() *types.DateTime {
	return clone.Pointer(r.stopTime)
}
