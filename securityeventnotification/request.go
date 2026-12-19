package securityeventnotification

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of SecurityEventNotification.req in the
	// Security Whitepaper.
	sectionReq = "Security 5.15"
	// maxType is the maximum length of type, in characters (string[50]).
	maxType = 50
	// maxTechInfo is the maximum length of techInfo, in characters
	// (string[0..255]).
	maxTechInfo = 255
)

// ReqFields holds the fields of a SecurityEventNotification.req message
// (Security Whitepaper section 5.15). Build each typed field with its
// constructor in ocpp16types.
type ReqFields struct {
	// Type is type, string[50], 1..1. Spec: "Required. Type of the security
	// event (See list of currently known security events)"
	Type string
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Date and time at
	// which the event occurred."
	Timestamp types.DateTime
	// TechInfo is techInfo, string[0..255], 0..1. Spec: "Additional information
	// about the occurred security event." Set it to nil to leave the field
	// absent.
	TechInfo *string
}

// Req is the SecurityEventNotification.req message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System.
//
// Fields: type (string[50], 1..1), timestamp ([types.DateTime], 1..1) and
// techInfo (string[0..255], 0..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.15
// SecurityEventNotification.req.
type Req struct {
	eventType string
	timestamp types.DateTime
	techInfo  *string
}

// NewReq returns the SecurityEventNotification.req message with the given
// fields. It returns an error, a join of [*types.ValidationError] values, if:
//   - type has more than 50 characters: its field type is string[50] (section
//     5.15). The error wraps [types.ErrInvalidValue].
//   - techInfo is present and has more than 255 characters: its field type is
//     string[0..255] (section 5.15). The error wraps [types.ErrInvalidValue].
//   - type, or techInfo when present, is not printable ASCII (OCPP 1.6 section
//     2.2, as the whitepaper does not define string). The error wraps
//     [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.String(
			"type",
			fields.Type,
			maxType,
			"string[50]",
			sectionReq,
		),
		checkTechInfo(fields.TechInfo),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		eventType: fields.Type,
		timestamp: fields.Timestamp,
		techInfo:  clone.Pointer(fields.TechInfo),
	}, nil
}

// checkTechInfo checks the field type string[0..255] of techInfo when the
// message has a techInfo.
func checkTechInfo(techInfo *string) error {
	if techInfo == nil {
		return nil
	}

	return check.String(
		"techInfo",
		*techInfo,
		maxTechInfo,
		"string[0..255]",
		sectionReq,
	)
}

// Type returns type (section 5.15): "Type of the security event (See list of
// currently known security events)"
func (r Req) Type() string {
	return r.eventType
}

// Timestamp returns timestamp (section 5.15): "Date and time at which the event
// occurred."
func (r Req) Timestamp() types.DateTime {
	return r.timestamp
}

// TechInfo returns a copy of techInfo (section 5.15), or nil when the message
// has none: "Additional information about the occurred security event."
func (r Req) TechInfo() *string {
	return clone.Pointer(r.techInfo)
}
