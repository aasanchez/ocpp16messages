package triggermessage

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of TriggerMessage.conf in OCPP 1.6.
const sectionConf = "6.52"

// ConfFields holds the fields of a TriggerMessage.conf message (section 6.52).
type ConfFields struct {
	// Status is status, TriggerMessageStatus, 1..1. Spec: "Required. Indicates
	// whether the Charge Point will send the requested notification or not."
	Status types.TriggerMessageStatus
}

// Conf is the OCPP 1.6 TriggerMessage.conf message, sent by the Charge Point
// to the Central System in response to a TriggerMessage.req message.
//
// Fields: status ([types.TriggerMessageStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.52 TriggerMessage.conf.
type Conf struct {
	status types.TriggerMessageStatus
}

// NewConf returns the TriggerMessage.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it wraps
// [types.ErrEmptyValue]) or not a value of TriggerMessageStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "TriggerMessageStatus", fields.Status, sectionConf, "7.44",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.52): "Indicates whether the Charge Point
// will send the requested notification or not."
func (c Conf) Status() types.TriggerMessageStatus {
	return c.status
}
