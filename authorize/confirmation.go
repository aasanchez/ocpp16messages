package authorize

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// ConfFields holds the fields of an Authorize.conf message (section 6.2).
// Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// IdTagInfo is idTagInfo, IdTagInfo, 1..1. Spec: "Required. This
	// contains information about authorization status, expiry and parent
	// id."
	IdTagInfo types.IdTagInfo
}

// Conf is the OCPP 1.6 Authorize.conf message, sent by the Central System
// to the Charge Point in response to an Authorize.req message.
//
// Fields: idTagInfo ([types.IdTagInfo], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.2 Authorize.conf.
type Conf struct {
	idTagInfo types.IdTagInfo
}

// NewConf returns the Authorize.conf message with the given fields, or an
// error if idTagInfo was not built by [types.NewIdTagInfo], such as the zero
// value types.IdTagInfo{}. The error is a [*types.ValidationError] whose
// Field starts with "idTagInfo", such as "idTagInfo.status".
func NewConf(fields ConfFields) (Conf, error) {
	err := check.IdTagInfo(fields.IdTagInfo)
	if err != nil {
		return Conf{}, check.InField("idTagInfo", err)
	}

	return Conf{idTagInfo: fields.IdTagInfo}, nil
}

// IdTagInfo returns idTagInfo (section 6.2): "This contains information
// about authorization status, expiry and parent id."
func (c Conf) IdTagInfo() types.IdTagInfo {
	return c.idTagInfo
}
