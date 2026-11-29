package stoptransaction

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ConfFields holds the fields of a StopTransaction.conf message (section
// 6.50). Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// IdTagInfo is idTagInfo, IdTagInfo, 0..1. Spec: "Optional. This contains
	// information about authorization status, expiry and parent id. It is
	// optional, because a transaction may have been stopped without an
	// identifier."
	IdTagInfo *types.IdTagInfo
}

// Conf is the OCPP 1.6 StopTransaction.conf message, sent by the Central
// System to the Charge Point in response to a StopTransaction.req message.
//
// Fields: idTagInfo ([types.IdTagInfo], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.50 StopTransaction.conf.
type Conf struct {
	idTagInfo *types.IdTagInfo
}

// NewConf returns the StopTransaction.conf message with the given fields,
// or an error if idTagInfo is not nil and was not built by
// [types.NewIdTagInfo], such as a pointer to the zero value
// types.IdTagInfo{}. The error is a [*types.ValidationError] whose Field
// starts with "idTagInfo", such as "idTagInfo.status".
func NewConf(fields ConfFields) (Conf, error) {
	if fields.IdTagInfo != nil {
		err := check.IdTagInfo(*fields.IdTagInfo)
		if err != nil {
			return Conf{}, check.InField("idTagInfo", err)
		}
	}

	return Conf{idTagInfo: clone.Pointer(fields.IdTagInfo)}, nil
}

// IdTagInfo returns a copy of idTagInfo (section 6.50), or nil when the
// message has none: "This contains information about authorization status,
// expiry and parent id. It is optional, because a transaction may have been
// stopped without an identifier."
func (c Conf) IdTagInfo() *types.IdTagInfo {
	return clone.Pointer(c.idTagInfo)
}
