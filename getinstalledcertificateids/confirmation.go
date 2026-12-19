package getinstalledcertificateids

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of GetInstalledCertificateIds.conf in the
	// Security Whitepaper.
	sectionConf = "Security 5.8"
)

// ConfFields holds the fields of a GetInstalledCertificateIds.conf message
// (Security Whitepaper section 5.8). Build each typed field with its
// constructor in ocpp16types.
type ConfFields struct {
	// Status is status, GetInstalledCertificateStatusEnumType, 1..1. Spec:
	// "Required. Charge Point indicates if it can process the request."
	Status types.GetInstalledCertificateStatusEnumType
	// CertificateHashData is certificateHashData, CertificateHashDataType,
	// 0..*. Spec: "Optional. The Charge Point includes the Certificate
	// information for each available certificate." A nil or empty slice means
	// the message has none.
	CertificateHashData []types.CertificateHashDataType
}

// Conf is the GetInstalledCertificateIds.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System in response to a
// GetInstalledCertificateIds.req message.
//
// Fields: status ([types.GetInstalledCertificateStatusEnumType], 1..1) and
// certificateHashData ([types.CertificateHashDataType], 0..*).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.8
// GetInstalledCertificateIds.conf.
type Conf struct {
	status              types.GetInstalledCertificateStatusEnumType
	certificateHashData []types.CertificateHashDataType
}

// NewConf returns the GetInstalledCertificateIds.conf message with the given
// fields. It returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of GetInstalledCertificateStatusEnumType (section 6.11; the error wraps
//     [types.ErrInvalidValue]).
//   - an item of certificateHashData breaks a rule of
//     [types.CertificateHashDataType] (section 6.1), such as the zero value,
//     which has no hashAlgorithm. The Field of the error has the path of the
//     item, such as "certificateHashData[0].hashAlgorithm".
func NewConf(fields ConfFields) (Conf, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"GetInstalledCertificateStatusEnumType",
			fields.Status,
			sectionConf,
			"Security 6.11",
		),
		check.CertificateHashDataList(
			"certificateHashData",
			fields.CertificateHashData,
		),
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status:              fields.Status,
		certificateHashData: clone.Slice(fields.CertificateHashData),
	}, nil
}

// Status returns status (section 5.8): "Charge Point indicates if it can
// process the request."
func (c Conf) Status() types.GetInstalledCertificateStatusEnumType {
	return c.status
}

// CertificateHashData returns a copy of certificateHashData (section 5.8): "The
// Charge Point includes the Certificate information for each available
// certificate." A change to the returned slice does not change the message.
func (c Conf) CertificateHashData() []types.CertificateHashDataType {
	return clone.Slice(c.certificateHashData)
}
