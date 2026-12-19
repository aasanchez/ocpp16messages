package certificatesigned

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
)

const (
	// sectionReq is the section of CertificateSigned.req in the Security
	// Whitepaper.
	sectionReq = "Security 5.1"
	// maxCertificateChain is the maximum length of certificateChain, in
	// characters (string[0..10000]).
	maxCertificateChain = 10000
)

// ReqFields holds the fields of a CertificateSigned.req message (Security
// Whitepaper section 5.1).
type ReqFields struct {
	// CertificateChain is certificateChain, string[0..10000], 1..1. Spec:
	// "Required. The signed PEM encoded X.509 certificates. This can also
	// contain the necessary sub CA certificates. The maximum size of this field
	// is be limited by the configuration key: CertificateSignedMaxSize."
	CertificateChain string
}

// Req is the CertificateSigned.req message of the OCPP 1.6 Security Whitepaper,
// sent by the Central System to the Charge Point.
//
// Fields: certificateChain (string[0..10000], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.1
// CertificateSigned.req.
type Req struct {
	certificateChain string
}

// NewReq returns the CertificateSigned.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - certificateChain has more than 10000 characters: its field type is
//     string[0..10000] (section 5.1). The error wraps [types.ErrInvalidValue].
//   - certificateChain holds a character that is not printable ASCII, CR or LF:
//     OCPP 1.6 section 2.2 allows only printable ASCII, and certificateChain is
//     PEM text (requirement A00.FR.507). The error wraps
//     [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := check.PEMString(
		"certificateChain",
		fields.CertificateChain,
		maxCertificateChain,
		"string[0..10000]",
		sectionReq,
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		certificateChain: fields.CertificateChain,
	}, nil
}

// CertificateChain returns certificateChain (section 5.1): "The signed PEM
// encoded X.509 certificates. This can also contain the necessary sub CA
// certificates. The maximum size of this field is be limited by the
// configuration key: CertificateSignedMaxSize."
func (r Req) CertificateChain() string {
	return r.certificateChain
}
