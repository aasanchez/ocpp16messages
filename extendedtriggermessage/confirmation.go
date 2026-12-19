package extendedtriggermessage

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of ExtendedTriggerMessage.conf in the Security
	// Whitepaper.
	sectionConf = "Security 5.6"
)

// ConfFields holds the fields of a ExtendedTriggerMessage.conf message
// (Security Whitepaper section 5.6). Build each typed field with its
// constructor in ocpp16types.
type ConfFields struct {
	// Status is status, TriggerMessageStatusEnumType, 1..1. Spec: "Required.
	// Indicates whether the Charge Point will send the requested notification
	// or not."
	Status types.TriggerMessageStatusEnumType
}

// Conf is the ExtendedTriggerMessage.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Charge Point to the Central System in response to a
// ExtendedTriggerMessage.req message.
//
// Fields: status ([types.TriggerMessageStatusEnumType], 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.6
// ExtendedTriggerMessage.conf.
type Conf struct {
	status types.TriggerMessageStatusEnumType
}

// NewConf returns the ExtendedTriggerMessage.conf message with the given
// fields. It returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of TriggerMessageStatusEnumType (section 6.17; the error wraps
//     [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status",
		"TriggerMessageStatusEnumType",
		fields.Status,
		sectionConf,
		"Security 6.17",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status: fields.Status,
	}, nil
}

// Status returns status (section 5.6): "Indicates whether the Charge Point will
// send the requested notification or not."
func (c Conf) Status() types.TriggerMessageStatusEnumType {
	return c.status
}
