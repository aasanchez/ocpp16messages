package deletecertificate

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a DeleteCertificate.req message (Security
// Whitepaper section 5.3). Build each typed field with its constructor in
// ocpp16types.
type ReqFields struct {
	// CertificateHashData is certificateHashData, CertificateHashDataType,
	// 1..1. Spec: "Required. Indicates the certificate of which deletion is
	// requested."
	CertificateHashData types.CertificateHashDataType
}

// Req is the DeleteCertificate.req message of the OCPP 1.6 Security Whitepaper,
// sent by the Central System to the Charge Point.
//
// Fields: certificateHashData ([types.CertificateHashDataType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.3
// DeleteCertificate.req.
type Req struct {
	certificateHashData types.CertificateHashDataType
}

// NewReq returns the DeleteCertificate.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - certificateHashData breaks a rule of [types.CertificateHashDataType]
//     (section 6.1), such as the zero value, which has no hashAlgorithm. The
//     Field of the error has the path of the field, such as
//     "certificateHashData.hashAlgorithm".
func NewReq(fields ReqFields) (Req, error) {
	err := check.InField(
		"certificateHashData",
		check.CertificateHashData(fields.CertificateHashData),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		certificateHashData: fields.CertificateHashData,
	}, nil
}

// CertificateHashData returns certificateHashData (section 5.3): "Indicates the
// certificate of which deletion is requested."
func (r Req) CertificateHashData() types.CertificateHashDataType {
	return r.certificateHashData
}
