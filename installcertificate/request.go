package installcertificate

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of InstallCertificate.req in the Security
	// Whitepaper.
	sectionReq = "Security 5.11"
	// maxCertificate is the maximum length of certificate, in characters
	// (string[0..5500]).
	maxCertificate = 5500
)

// ReqFields holds the fields of a InstallCertificate.req message (Security
// Whitepaper section 5.11). Build each typed field with its constructor in
// ocpp16types.
type ReqFields struct {
	// CertificateType is certificateType, CertificateUseEnumType, 1..1. Spec:
	// "Required. Indicates the certificate type that is sent."
	CertificateType types.CertificateUseEnumType
	// Certificate is certificate, string[0..5500], 1..1. Spec: "Required. An
	// PEM encoded X.509 certificate."
	Certificate string
}

// Req is the InstallCertificate.req message of the OCPP 1.6 Security
// Whitepaper, sent by the Central System to the Charge Point.
//
// Fields: certificateType ([types.CertificateUseEnumType], 1..1) and
// certificate (string[0..5500], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.11
// InstallCertificate.req.
type Req struct {
	certificateType types.CertificateUseEnumType
	certificate     string
}

// NewReq returns the InstallCertificate.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - certificateType is empty (the error wraps [types.ErrEmptyValue]) or not
//     a value of CertificateUseEnumType (section 6.4; the error wraps
//     [types.ErrInvalidValue]).
//   - certificate has more than 5500 characters: its field type is
//     string[0..5500] (section 5.11). The error wraps [types.ErrInvalidValue].
//   - certificate holds a character that is not printable ASCII, CR or LF: OCPP
//     1.6 section 2.2 allows only printable ASCII, and certificate is PEM text
//     (requirement A00.FR.507). The error wraps [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.RequiredEnum(
			"certificateType",
			"CertificateUseEnumType",
			fields.CertificateType,
			sectionReq,
			"Security 6.4",
		),
		check.PEMString(
			"certificate",
			fields.Certificate,
			maxCertificate,
			"string[0..5500]",
			sectionReq,
		),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		certificateType: fields.CertificateType,
		certificate:     fields.Certificate,
	}, nil
}

// CertificateType returns certificateType (section 5.11): "Indicates the
// certificate type that is sent."
func (r Req) CertificateType() types.CertificateUseEnumType {
	return r.certificateType
}

// Certificate returns certificate (section 5.11): "An PEM encoded X.509
// certificate."
func (r Req) Certificate() string {
	return r.certificate
}
