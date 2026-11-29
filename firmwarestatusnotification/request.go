package firmwarestatusnotification

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionReq is the section of FirmwareStatusNotification.req in OCPP 1.6.
const sectionReq = "6.19"

// ReqFields holds the fields of a FirmwareStatusNotification.req message
// (section 6.19).
type ReqFields struct {
	// Status is status, FirmwareStatus, 1..1. Spec: "Required. This contains
	// the progress status of the firmware installation."
	Status types.FirmwareStatus
}

// Req is the OCPP 1.6 FirmwareStatusNotification.req message, sent by the
// Charge Point to the Central System.
//
// Fields: status ([types.FirmwareStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.19 FirmwareStatusNotification.req.
type Req struct {
	status types.FirmwareStatus
}

// NewReq returns the FirmwareStatusNotification.req message with the given
// fields, or a [*types.ValidationError] for the Field "status" if status is
// empty (it wraps [types.ErrEmptyValue]) or not a value of FirmwareStatus (it
// wraps [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"status", "FirmwareStatus", fields.Status, sectionReq, "7.25",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{status: fields.Status}, nil
}

// Status returns status (section 6.19): "This contains the progress status of
// the firmware installation."
func (r Req) Status() types.FirmwareStatus {
	return r.status
}
