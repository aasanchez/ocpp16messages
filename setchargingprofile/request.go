package setchargingprofile

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a SetChargingProfile.req message (section
// 6.43). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer, 1..1. Spec: "Required. The
	// connector to which the charging profile applies. If connectorId = 0, the
	// message contains an overall limit for the Charge Point."
	ConnectorId types.Integer
	// CsChargingProfiles is csChargingProfiles, ChargingProfile, 1..1. Spec:
	// "Required. The charging profile to be set at the Charge Point."
	CsChargingProfiles types.ChargingProfile
}

// Req is the OCPP 1.6 SetChargingProfile.req message, sent by the Central
// System to the Charge Point.
//
// Fields: connectorId ([types.Integer], 1..1) and csChargingProfiles
// ([types.ChargingProfile], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.43 SetChargingProfile.req.
type Req struct {
	connectorId        types.Integer
	csChargingProfiles types.ChargingProfile
}

// NewReq returns the SetChargingProfile.req message with the given fields,
// or an error if csChargingProfiles was not built by
// [types.NewChargingProfile], such as the zero value types.ChargingProfile{}.
// The error is a join of [*types.ValidationError] values whose Field starts
// with "csChargingProfiles", such as "csChargingProfiles.chargingSchedule".
func NewReq(fields ReqFields) (Req, error) {
	err := check.ChargingProfile(fields.CsChargingProfiles)
	if err != nil {
		return Req{}, check.InField("csChargingProfiles", err)
	}

	return Req{
		connectorId:        fields.ConnectorId,
		csChargingProfiles: fields.CsChargingProfiles,
	}, nil
}

// ConnectorId returns connectorId (section 6.43): "The connector to which the
// charging profile applies. If connectorId = 0, the message contains an
// overall limit for the Charge Point."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// CsChargingProfiles returns csChargingProfiles (section 6.43): "The charging
// profile to be set at the Charge Point."
func (r Req) CsChargingProfiles() types.ChargingProfile {
	return r.csChargingProfiles
}
