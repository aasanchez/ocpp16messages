package remotestarttransaction

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of RemoteStartTransaction.req in OCPP 1.6.
	sectionReq = "6.33"
	// ruleConnectorId is the spec rule of connectorId (section 6.33).
	ruleConnectorId = "connectorId SHALL be > 0"
	// rulePurpose is the spec rule of chargingProfile (section 6.33).
	rulePurpose = "ChargingProfilePurpose MUST be set to TxProfile"
	// fieldPurpose is the path of the purpose of chargingProfile.
	fieldPurpose = "chargingProfile.chargingProfilePurpose"
)

// ReqFields holds the fields of a RemoteStartTransaction.req message
// (section 6.33). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer, 0..1. Spec: "Optional. Number of
	// the connector on which to start the transaction. connectorId SHALL be >
	// 0"
	ConnectorId *types.Integer
	// IdTag is idTag, IdToken, 1..1. Spec: "Required. The identifier that
	// Charge Point must use to start a transaction."
	IdTag types.IdToken
	// ChargingProfile is chargingProfile, ChargingProfile, 0..1. Spec:
	// "Optional. Charging Profile to be used by the Charge Point for the
	// requested transaction. ChargingProfilePurpose MUST be set to TxProfile"
	ChargingProfile *types.ChargingProfile
}

// Req is the OCPP 1.6 RemoteStartTransaction.req message, sent by the
// Central System to the Charge Point.
//
// Fields: connectorId ([types.Integer], 0..1), idTag ([types.IdToken], 1..1)
// and chargingProfile ([types.ChargingProfile], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.33 RemoteStartTransaction.req.
type Req struct {
	connectorId     *types.Integer
	idTag           types.IdToken
	chargingProfile *types.ChargingProfile
}

// NewReq returns the RemoteStartTransaction.req message with the given
// fields. It returns an error, a join of [*types.ValidationError] values,
// if:
//   - connectorId is present and 0 or less (rule "connectorId SHALL be >
//     0"). The error wraps [types.ErrInvalidValue].
//   - chargingProfile is present and was not built by
//     [types.NewChargingProfile], such as the zero value
//     types.ChargingProfile{}. The Field of the error starts with
//     "chargingProfile", such as "chargingProfile.chargingSchedule".
//   - chargingProfile is present and its chargingProfilePurpose is not
//     TxProfile (rule "ChargingProfilePurpose MUST be set to TxProfile"). The
//     error wraps [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		checkConnectorId(fields.ConnectorId),
		checkChargingProfile(fields.ChargingProfile),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:     clone.Pointer(fields.ConnectorId),
		idTag:           fields.IdTag,
		chargingProfile: clone.Pointer(fields.ChargingProfile),
	}, nil
}

// checkConnectorId checks the rule "connectorId SHALL be > 0" when the
// message has a connectorId.
func checkConnectorId(connectorId *types.Integer) error {
	if connectorId == nil {
		return nil
	}

	return check.AboveZero(
		"connectorId", *connectorId, ruleConnectorId, sectionReq,
	)
}

// checkChargingProfile checks a chargingProfile that the message has: the
// rules of ChargingProfile (section 7.8), then the rule of section 6.33 on
// its purpose.
func checkChargingProfile(profile *types.ChargingProfile) error {
	if profile == nil {
		return nil
	}

	err := check.ChargingProfile(*profile)
	if err != nil {
		return check.InField("chargingProfile", err)
	}

	purpose := profile.ChargingProfilePurpose()
	if purpose == types.ChargingProfilePurposeTypeTxProfile {
		return nil
	}

	return check.Invalid(
		fieldPurpose, "ChargingProfilePurposeType", purpose.String(),
		rulePurpose, sectionReq,
	)
}

// ConnectorId returns a copy of connectorId (section 6.33), or nil when the
// message has none: "Number of the connector on which to start the
// transaction."
func (r Req) ConnectorId() *types.Integer {
	return clone.Pointer(r.connectorId)
}

// IdTag returns idTag (section 6.33): "The identifier that Charge Point must
// use to start a transaction."
func (r Req) IdTag() types.IdToken {
	return r.idTag
}

// ChargingProfile returns a copy of chargingProfile (section 6.33), or nil
// when the message has none: "Charging Profile to be used by the Charge
// Point for the requested transaction."
func (r Req) ChargingProfile() *types.ChargingProfile {
	return clone.Pointer(r.chargingProfile)
}
