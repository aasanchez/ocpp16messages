package signedupdatefirmware

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of SignedUpdateFirmware.conf in the Security
	// Whitepaper.
	sectionConf = "Security 5.22"
)

// ConfFields holds the fields of a SignedUpdateFirmware.conf message (Security
// Whitepaper section 5.22). Build each typed field with its constructor in
// ocpp16types.
type ConfFields struct {
	// Status is status, UpdateFirmwareStatusEnumType, 1..1. Spec: "Required.
	// This field indicates whether the Charge Point was able to accept the
	// request."
	Status types.UpdateFirmwareStatusEnumType
}

// Conf is the SignedUpdateFirmware.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System in response to a
// SignedUpdateFirmware.req message.
//
// Fields: status ([types.UpdateFirmwareStatusEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.22
// SignedUpdateFirmware.conf.
type Conf struct {
	status types.UpdateFirmwareStatusEnumType
}

// NewConf returns the SignedUpdateFirmware.conf message with the given fields.
// It returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of UpdateFirmwareStatusEnumType (section 6.18; the error wraps
//     [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status",
		"UpdateFirmwareStatusEnumType",
		fields.Status,
		sectionConf,
		"Security 6.18",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status: fields.Status,
	}, nil
}

// Status returns status (section 5.22): "This field indicates whether the
// Charge Point was able to accept the request."
func (c Conf) Status() types.UpdateFirmwareStatusEnumType {
	return c.status
}
