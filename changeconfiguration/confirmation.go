package changeconfiguration

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of ChangeConfiguration.conf in OCPP 1.6.
const sectionConf = "6.10"

// ConfFields holds the fields of a ChangeConfiguration.conf message (section
// 6.10).
type ConfFields struct {
	// Status is status, ConfigurationStatus, 1..1. Spec: "Required. Returns
	// whether configuration change has been accepted."
	Status types.ConfigurationStatus
}

// Conf is the OCPP 1.6 ChangeConfiguration.conf message, sent by the Charge
// Point to the Central System in response to a ChangeConfiguration.req
// message.
//
// Fields: status ([types.ConfigurationStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.10 ChangeConfiguration.conf.
type Conf struct {
	status types.ConfigurationStatus
}

// NewConf returns the ChangeConfiguration.conf message with the given fields,
// or a [*types.ValidationError] for the Field "status" if status is empty (it
// wraps [types.ErrEmptyValue]) or not a value of ConfigurationStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "ConfigurationStatus", fields.Status, sectionConf, "7.22",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.10): "Returns whether configuration change
// has been accepted."
func (c Conf) Status() types.ConfigurationStatus {
	return c.status
}
