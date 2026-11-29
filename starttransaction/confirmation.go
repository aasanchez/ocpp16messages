package starttransaction

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// ConfFields holds the fields of a StartTransaction.conf message (section
// 6.46). Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// IdTagInfo is idTagInfo, IdTagInfo, 1..1. Spec: "Required. This contains
	// information about authorization status, expiry and parent id."
	IdTagInfo types.IdTagInfo
	// TransactionId is transactionId, integer, 1..1. Spec: "Required. This
	// contains the transaction id supplied by the Central System. It is
	// RECOMMENDED to use unique positive numbers for transactionIds. Negative
	// numbers and zero (0) are possible, but don't have any special meaning to
	// the Charge Point (they don't mean the transaction is rejected or
	// something like that.) Note that the Charge Point might use transactionId
	// = -1 in transaction related message when the Charge Point was not able
	// to successfully deliver the StartTransaction.req."
	TransactionId types.Integer
}

// Conf is the OCPP 1.6 StartTransaction.conf message, sent by the Central
// System to the Charge Point in response to a StartTransaction.req message.
// The description of transactionId is the one of errata v4.0, item 3.54.
//
// Fields: idTagInfo ([types.IdTagInfo], 1..1) and transactionId
// ([types.Integer], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.46 StartTransaction.conf.
type Conf struct {
	idTagInfo     types.IdTagInfo
	transactionId types.Integer
}

// NewConf returns the StartTransaction.conf message with the given fields,
// or an error if idTagInfo was not built by [types.NewIdTagInfo], such as the
// zero value types.IdTagInfo{}. The error is a [*types.ValidationError]
// whose Field starts with "idTagInfo", such as "idTagInfo.status".
func NewConf(fields ConfFields) (Conf, error) {
	err := check.IdTagInfo(fields.IdTagInfo)
	if err != nil {
		return Conf{}, check.InField("idTagInfo", err)
	}

	return Conf{
		idTagInfo:     fields.IdTagInfo,
		transactionId: fields.TransactionId,
	}, nil
}

// IdTagInfo returns idTagInfo (section 6.46): "This contains information about
// authorization status, expiry and parent id."
func (c Conf) IdTagInfo() types.IdTagInfo {
	return c.idTagInfo
}

// TransactionId returns transactionId (section 6.46): "This contains the
// transaction id supplied by the Central System. It is RECOMMENDED to use
// unique positive numbers for transactionIds. Negative numbers and zero (0)
// are possible, but don't have any special meaning to the Charge Point (they
// don't mean the transaction is rejected or something like that.) Note that
// the Charge Point might use transactionId = -1 in transaction related message
// when the Charge Point was not able to successfully deliver the
// StartTransaction.req."
func (c Conf) TransactionId() types.Integer {
	return c.transactionId
}
