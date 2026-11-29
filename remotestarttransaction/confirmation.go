package remotestarttransaction

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of RemoteStartTransaction.conf in OCPP 1.6.
const sectionConf = "6.34"

// ConfFields holds the fields of a RemoteStartTransaction.conf message
// (section 6.34).
type ConfFields struct {
	// Status is status, RemoteStartStopStatus, 1..1. Spec: "Required. Status
	// indicating whether Charge Point accepts the request to start a
	// transaction."
	Status types.RemoteStartStopStatus
}

// Conf is the OCPP 1.6 RemoteStartTransaction.conf message, sent by the Charge
// Point to the Central System in response to a RemoteStartTransaction.req
// message.
//
// Fields: status ([types.RemoteStartStopStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.34 RemoteStartTransaction.conf.
type Conf struct {
	status types.RemoteStartStopStatus
}

// NewConf returns the RemoteStartTransaction.conf message with the given
// fields, or a [*types.ValidationError] for the Field "status" if status is
// empty (it wraps [types.ErrEmptyValue]) or not a value of
// RemoteStartStopStatus (it wraps [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "RemoteStartStopStatus", fields.Status, sectionConf, "7.39",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.34): "Status indicating whether Charge
// Point accepts the request to start a transaction."
func (c Conf) Status() types.RemoteStartStopStatus {
	return c.status
}
