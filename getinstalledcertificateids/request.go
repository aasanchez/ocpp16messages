package getinstalledcertificateids

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of GetInstalledCertificateIds.req in the
	// Security Whitepaper.
	sectionReq = "Security 5.7"
)

// ReqFields holds the fields of a GetInstalledCertificateIds.req message
// (Security Whitepaper section 5.7). Build each typed field with its
// constructor in ocpp16types.
type ReqFields struct {
	// CertificateType is certificateType, CertificateUseEnumType, 1..1. Spec:
	// "Required. Indicates the type of certificates requested."
	CertificateType types.CertificateUseEnumType
}

// Req is the GetInstalledCertificateIds.req message of the OCPP 1.6 Security
// Whitepaper, sent by the Central System to the Charge Point.
//
// Fields: certificateType ([types.CertificateUseEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.7
// GetInstalledCertificateIds.req.
type Req struct {
	certificateType types.CertificateUseEnumType
}

// NewReq returns the GetInstalledCertificateIds.req message with the given
// fields. It returns an error, a join of [*types.ValidationError] values, if:
//   - certificateType is empty (the error wraps [types.ErrEmptyValue]) or not
//     a value of CertificateUseEnumType (section 6.4; the error wraps
//     [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"certificateType",
		"CertificateUseEnumType",
		fields.CertificateType,
		sectionReq,
		"Security 6.4",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		certificateType: fields.CertificateType,
	}, nil
}

// CertificateType returns certificateType (section 5.7): "Indicates the type of
// certificates requested."
func (r Req) CertificateType() types.CertificateUseEnumType {
	return r.certificateType
}
