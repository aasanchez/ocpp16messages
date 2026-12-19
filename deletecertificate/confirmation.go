package deletecertificate

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of DeleteCertificate.conf in the Security
	// Whitepaper.
	sectionConf = "Security 5.4"
)

// ConfFields holds the fields of a DeleteCertificate.conf message (Security
// Whitepaper section 5.4). Build each typed field with its constructor in
// ocpp16types.
type ConfFields struct {
	// Status is status, DeleteCertificateStatusEnumType, 1..1. Spec: "Required.
	// Charge Point indicates if it can process the request."
	Status types.DeleteCertificateStatusEnumType
}

// Conf is the DeleteCertificate.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System in response to a
// DeleteCertificate.req message.
//
// Fields: status ([types.DeleteCertificateStatusEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.4
// DeleteCertificate.conf.
type Conf struct {
	status types.DeleteCertificateStatusEnumType
}

// NewConf returns the DeleteCertificate.conf message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of DeleteCertificateStatusEnumType (section 6.7; the error wraps
//     [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status",
		"DeleteCertificateStatusEnumType",
		fields.Status,
		sectionConf,
		"Security 6.7",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status: fields.Status,
	}, nil
}

// Status returns status (section 5.4): "Charge Point indicates if it can
// process the request."
func (c Conf) Status() types.DeleteCertificateStatusEnumType {
	return c.status
}
