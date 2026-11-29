package diagnosticsstatusnotification

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionReq is the section of DiagnosticsStatusNotification.req in OCPP 1.6.
const sectionReq = "6.17"

// ReqFields holds the fields of a DiagnosticsStatusNotification.req message
// (section 6.17).
type ReqFields struct {
	// Status is status, DiagnosticsStatus, 1..1. Spec: "Required. This
	// contains the status of the diagnostics upload."
	Status types.DiagnosticsStatus
}

// Req is the OCPP 1.6 DiagnosticsStatusNotification.req message, sent by the
// Charge Point to the Central System.
//
// Fields: status ([types.DiagnosticsStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.17 DiagnosticsStatusNotification.req.
type Req struct {
	status types.DiagnosticsStatus
}

// NewReq returns the DiagnosticsStatusNotification.req message with the given
// fields, or a [*types.ValidationError] for the Field "status" if status is
// empty (it wraps [types.ErrEmptyValue]) or not a value of DiagnosticsStatus
// (it wraps [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"status", "DiagnosticsStatus", fields.Status, sectionReq, "7.24",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{status: fields.Status}, nil
}

// Status returns status (section 6.17): "This contains the status of the
// diagnostics upload."
func (r Req) Status() types.DiagnosticsStatus {
	return r.status
}
