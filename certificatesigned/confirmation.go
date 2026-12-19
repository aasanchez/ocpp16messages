package certificatesigned

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of CertificateSigned.conf in the Security
	// Whitepaper.
	sectionConf = "Security 5.2"
)

// ConfFields holds the fields of a CertificateSigned.conf message (Security
// Whitepaper section 5.2). Build each typed field with its constructor in
// ocpp16types.
type ConfFields struct {
	// Status is status, CertificateSignedStatusEnumType, 1..1. Spec: "Required.
	// Returns whether certificate signing has been accepted, otherwise
	// rejected."
	Status types.CertificateSignedStatusEnumType
}

// Conf is the CertificateSigned.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System in response to a
// CertificateSigned.req message.
//
// Fields: status ([types.CertificateSignedStatusEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.2
// CertificateSigned.conf.
type Conf struct {
	status types.CertificateSignedStatusEnumType
}

// NewConf returns the CertificateSigned.conf message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of CertificateSignedStatusEnumType (section 6.2; the error wraps
//     [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status",
		"CertificateSignedStatusEnumType",
		fields.Status,
		sectionConf,
		"Security 6.2",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status: fields.Status,
	}, nil
}

// Status returns status (section 5.2): "Returns whether certificate signing has
// been accepted, otherwise rejected."
func (c Conf) Status() types.CertificateSignedStatusEnumType {
	return c.status
}
