package signcertificate

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
)

const (
	// sectionReq is the section of SignCertificate.req in the Security
	// Whitepaper.
	sectionReq = "Security 5.17"
	// maxCsr is the maximum length of csr, in characters (string[0..5500]).
	maxCsr = 5500
)

// ReqFields holds the fields of a SignCertificate.req message (Security
// Whitepaper section 5.17).
type ReqFields struct {
	// Csr is csr, string[0..5500], 1..1. Spec: "Required. The Charge Point
	// SHALL send the public key in form of a Certificate Signing Request (CSR)
	// as described in RFC 2986 [14] and then PEM encoded, using the
	// SignCertificate.req message."
	Csr string
}

// Req is the SignCertificate.req message of the OCPP 1.6 Security Whitepaper,
// sent by the Charge Point to the Central System.
//
// Fields: csr (string[0..5500], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.17
// SignCertificate.req.
type Req struct {
	csr string
}

// NewReq returns the SignCertificate.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - csr has more than 5500 characters: its field type is string[0..5500]
//     (section 5.17). The error wraps [types.ErrInvalidValue].
//   - csr holds a character that is not printable ASCII, CR or LF: OCPP 1.6
//     section 2.2 allows only printable ASCII, and csr is PEM text (requirement
//     A00.FR.507). The error wraps [types.ErrInvalidValue].
func NewReq(fields ReqFields) (Req, error) {
	err := check.PEMString(
		"csr",
		fields.Csr,
		maxCsr,
		"string[0..5500]",
		sectionReq,
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		csr: fields.Csr,
	}, nil
}

// Csr returns csr (section 5.17): "The Charge Point SHALL send the public key
// in form of a Certificate Signing Request (CSR) as described in RFC 2986 [14]
// and then PEM encoded, using the SignCertificate.req message."
func (r Req) Csr() string {
	return r.csr
}
