package installcertificate

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of InstallCertificate.conf in the Security
	// Whitepaper.
	sectionConf = "Security 5.12"
)

// ConfFields holds the fields of a InstallCertificate.conf message (Security
// Whitepaper section 5.12). Build each typed field with its constructor in
// ocpp16types.
type ConfFields struct {
	// Status is status, CertificateStatusEnumType, 1..1. Spec: "Required.
	// Charge Point indicates if installation was successful."
	Status types.CertificateStatusEnumType
}

// Conf is the InstallCertificate.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System in response to a
// InstallCertificate.req message.
//
// Fields: status ([types.CertificateStatusEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.12
// InstallCertificate.conf.
type Conf struct {
	status types.CertificateStatusEnumType
}

// NewConf returns the InstallCertificate.conf message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of CertificateStatusEnumType (section 6.3; the error wraps
//     [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status",
		"CertificateStatusEnumType",
		fields.Status,
		sectionConf,
		"Security 6.3",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status: fields.Status,
	}, nil
}

// Status returns status (section 5.12): "Charge Point indicates if installation
// was successful."
func (c Conf) Status() types.CertificateStatusEnumType {
	return c.status
}
