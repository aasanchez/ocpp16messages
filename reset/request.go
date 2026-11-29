package reset

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionReq is the section of Reset.req in OCPP 1.6.
const sectionReq = "6.39"

// ReqFields holds the fields of a Reset.req message (section 6.39).
type ReqFields struct {
	// Type is type, ResetType, 1..1. Spec: "Required. This contains the type
	// of reset that the Charge Point should perform."
	Type types.ResetType
}

// Req is the OCPP 1.6 Reset.req message, sent by the Central System to the
// Charge Point.
//
// Fields: type ([types.ResetType], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.39 Reset.req.
type Req struct {
	resetType types.ResetType
}

// NewReq returns the Reset.req message with the given fields, or a
// [*types.ValidationError] for the Field "type" if type is empty (it wraps
// [types.ErrEmptyValue]) or not a value of ResetType (it wraps
// [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"type", "ResetType", fields.Type, sectionReq, "7.42",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{resetType: fields.Type}, nil
}

// Type returns type (section 6.39): "This contains the type of reset that the
// Charge Point should perform."
func (r Req) Type() types.ResetType {
	return r.resetType
}
