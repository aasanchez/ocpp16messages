package clearcache

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of ClearCache.conf in OCPP 1.6.
const sectionConf = "6.12"

// ConfFields holds the fields of a ClearCache.conf message (section 6.12).
type ConfFields struct {
	// Status is status, ClearCacheStatus, 1..1. Spec: "Required. Accepted if
	// the Charge Point has executed the request, otherwise rejected."
	Status types.ClearCacheStatus
}

// Conf is the OCPP 1.6 ClearCache.conf message, sent by the Charge Point to
// the Central System in response to a ClearCache.req message.
//
// Fields: status ([types.ClearCacheStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.12 ClearCache.conf.
type Conf struct {
	status types.ClearCacheStatus
}

// NewConf returns the ClearCache.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it wraps
// [types.ErrEmptyValue]) or not a value of ClearCacheStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "ClearCacheStatus", fields.Status, sectionConf, "7.20",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status}, nil
}

// Status returns status (section 6.12): "Accepted if the Charge Point has
// executed the request, otherwise rejected."
func (c Conf) Status() types.ClearCacheStatus {
	return c.status
}
