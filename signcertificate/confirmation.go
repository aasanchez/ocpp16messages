package signcertificate

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of SignCertificate.conf in the Security
	// Whitepaper.
	sectionConf = "Security 5.18"
)

// ConfFields holds the fields of a SignCertificate.conf message (Security
// Whitepaper section 5.18). Build each typed field with its constructor in
// ocpp16types.
type ConfFields struct {
	// Status is status, GenericStatusEnumType, 1..1. Spec: "Required. Specifies
	// whether the Central System can process the request."
	Status types.GenericStatusEnumType
}

// Conf is the SignCertificate.conf message of the OCPP 1.6 Security Whitepaper,
// sent by the Central System to the Charge Point in response to a
// SignCertificate.req message.
//
// Fields: status ([types.GenericStatusEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.18
// SignCertificate.conf.
type Conf struct {
	status types.GenericStatusEnumType
}

// NewConf returns the SignCertificate.conf message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of GenericStatusEnumType (section 6.10; the error wraps
//     [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status",
		"GenericStatusEnumType",
		fields.Status,
		sectionConf,
		"Security 6.10",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status: fields.Status,
	}, nil
}

// Status returns status (section 5.18): "Specifies whether the Central System
// can process the request."
func (c Conf) Status() types.GenericStatusEnumType {
	return c.status
}
