package updatefirmware

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of an UpdateFirmware.req message (section 6.55).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// Location is location, anyURI, 1..1. Spec: "Required. This contains a
	// string containing a URI pointing to a location from which to retrieve
	// the firmware."
	Location string
	// Retries is retries, integer, 0..1. Spec: "Optional. This specifies how
	// many times Charge Point must try to download the firmware before giving
	// up. If this field is not present, it is left to Charge Point to decide
	// how many times it wants to retry."
	Retries *types.Integer
	// RetrieveDate is retrieveDate, dateTime, 1..1. Spec: "Required. This
	// contains the date and time after which the Charge Point is allowed to
	// retrieve the (new) firmware."
	RetrieveDate types.DateTime
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charge Point to decide how long to wait
	// between attempts."
	RetryInterval *types.Integer
}

// Req is the OCPP 1.6 UpdateFirmware.req message, sent by the Central System
// to the Charge Point.
//
// Fields: location (anyURI, 1..1), retries ([types.Integer], 0..1),
// retrieveDate ([types.DateTime], 1..1) and retryInterval ([types.Integer],
// 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.55 UpdateFirmware.req.
type Req struct {
	location      string
	retries       *types.Integer
	retrieveDate  types.DateTime
	retryInterval *types.Integer
}

// NewReq returns the UpdateFirmware.req message with the given fields. Section
// 6.55 adds no rule to its fields; location is an anyURI, which this package
// holds as text and does not check, so NewReq returns no error.
func NewReq(fields ReqFields) Req {
	return Req{
		location:      fields.Location,
		retries:       clone.Pointer(fields.Retries),
		retrieveDate:  fields.RetrieveDate,
		retryInterval: clone.Pointer(fields.RetryInterval),
	}
}

// Location returns location (section 6.55): "This contains a string containing
// a URI pointing to a location from which to retrieve the firmware."
func (r Req) Location() string {
	return r.location
}

// Retries returns a copy of retries (section 6.55), or nil when the message
// has none: "This specifies how many times Charge Point must try to download
// the firmware before giving up. If this field is not present, it is left to
// Charge Point to decide how many times it wants to retry."
func (r Req) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetrieveDate returns retrieveDate (section 6.55): "This contains the date
// and time after which the Charge Point is allowed to retrieve the (new)
// firmware."
func (r Req) RetrieveDate() types.DateTime {
	return r.retrieveDate
}

// RetryInterval returns a copy of retryInterval (section 6.55), or nil when
// the message has none: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charge Point to
// decide how long to wait between attempts."
func (r Req) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}
