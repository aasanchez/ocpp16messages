package clearchargingprofile

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a ClearChargingProfile.req message (section
// 6.13). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// Id is id, integer, 0..1. Spec: "Optional. The ID of the charging profile
	// to clear."
	Id *types.Integer
	// ConnectorId is connectorId, integer, 0..1. Spec: "Optional. Specifies
	// the ID of the connector for which to clear charging profiles. A
	// connectorId of zero (0) specifies the charging profile for the overall
	// Charge Point. Absence of this parameter means the clearing applies to
	// all charging profiles that match the other criteria in the request."
	ConnectorId *types.Integer
	// ChargingProfilePurpose is chargingProfilePurpose,
	// ChargingProfilePurposeType, 0..1. Spec: "Optional. Specifies to purpose
	// of the charging profiles that will be cleared, if they meet the other
	// criteria in the request."
	ChargingProfilePurpose *types.ChargingProfilePurposeType
	// StackLevel is stackLevel, integer, 0..1. Spec: "Optional. specifies the
	// stackLevel for which charging profiles will be cleared, if they meet the
	// other criteria in the request"
	StackLevel *types.Integer
}

// Req is the OCPP 1.6 ClearChargingProfile.req message, sent by the Central
// System to the Charge Point.
//
// Fields: id ([types.Integer], 0..1), connectorId ([types.Integer], 0..1),
// chargingProfilePurpose ([types.ChargingProfilePurposeType], 0..1) and
// stackLevel ([types.Integer], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.13 ClearChargingProfile.req.
type Req struct {
	id                     *types.Integer
	connectorId            *types.Integer
	chargingProfilePurpose *types.ChargingProfilePurposeType
	stackLevel             *types.Integer
}

// NewReq returns the ClearChargingProfile.req message with the given fields,
// or a [*types.ValidationError] for the Field "chargingProfilePurpose" if
// chargingProfilePurpose is present and is not a value of
// ChargingProfilePurposeType (section 7.10). The error wraps
// [types.ErrEmptyValue] for an empty value and [types.ErrInvalidValue] for any
// other text.
func NewReq(fields ReqFields) (Req, error) {
	err := check.OptionalEnum(
		"chargingProfilePurpose", "ChargingProfilePurposeType",
		fields.ChargingProfilePurpose, "7.10",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		id:                     clone.Pointer(fields.Id),
		connectorId:            clone.Pointer(fields.ConnectorId),
		chargingProfilePurpose: clone.Pointer(fields.ChargingProfilePurpose),
		stackLevel:             clone.Pointer(fields.StackLevel),
	}, nil
}

// Id returns a copy of id (section 6.13), or nil when the message has none:
// "The ID of the charging profile to clear."
func (r Req) Id() *types.Integer {
	return clone.Pointer(r.id)
}

// ConnectorId returns a copy of connectorId (section 6.13), or nil when the
// message has none: "Specifies the ID of the connector for which to clear
// charging profiles. A connectorId of zero (0) specifies the charging profile
// for the overall Charge Point. Absence of this parameter means the clearing
// applies to all charging profiles that match the other criteria in the
// request."
func (r Req) ConnectorId() *types.Integer {
	return clone.Pointer(r.connectorId)
}

// ChargingProfilePurpose returns a copy of chargingProfilePurpose (section
// 6.13), or nil when the message has none: "Specifies to purpose of the
// charging profiles that will be cleared, if they meet the other criteria in
// the request."
func (r Req) ChargingProfilePurpose() *types.ChargingProfilePurposeType {
	return clone.Pointer(r.chargingProfilePurpose)
}

// StackLevel returns a copy of stackLevel (section 6.13), or nil when the
// message has none: "specifies the stackLevel for which charging profiles will
// be cleared, if they meet the other criteria in the request"
func (r Req) StackLevel() *types.Integer {
	return clone.Pointer(r.stackLevel)
}
