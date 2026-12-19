package signedfirmwarestatusnotification

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of SignedFirmwareStatusNotification.req in the
	// Security Whitepaper.
	sectionReq = "Security 5.19"
)

// ReqFields holds the fields of a SignedFirmwareStatusNotification.req message
// (Security Whitepaper section 5.19). Build each typed field with its
// constructor in ocpp16types.
type ReqFields struct {
	// Status is status, FirmwareStatusEnumType, 1..1. Spec: "Required. This
	// contains the progress status of the firmware installation."
	Status types.FirmwareStatusEnumType
	// RequestId is requestId, integer, 0..1. Spec: "Optional. The request id
	// that was provided in the SignedUpdateFirmware.req that started this
	// firmware update. This field is mandatory, unless the message was
	// triggered by a TriggerMessage.req or the ExtendedTriggerMessage.req AND
	// there is no firmware update ongoing." Set it to nil to leave the field
	// absent.
	RequestId *types.Integer
}

// Req is the SignedFirmwareStatusNotification.req message of the OCPP 1.6
// Security Whitepaper, sent by the Charge Point to the Central System.
//
// Fields: status ([types.FirmwareStatusEnumType], 1..1) and requestId
// ([types.Integer], 0..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.19
// SignedFirmwareStatusNotification.req.
type Req struct {
	status    types.FirmwareStatusEnumType
	requestId *types.Integer
}

// NewReq returns the SignedFirmwareStatusNotification.req message with the
// given fields. It returns an error, a join of [*types.ValidationError] values,
// if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of FirmwareStatusEnumType (section 6.8; the error wraps
//     [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := check.RequiredEnum(
		"status",
		"FirmwareStatusEnumType",
		fields.Status,
		sectionReq,
		"Security 6.8",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		status:    fields.Status,
		requestId: clone.Pointer(fields.RequestId),
	}, nil
}

// Status returns status (section 5.19): "This contains the progress status of
// the firmware installation."
func (r Req) Status() types.FirmwareStatusEnumType {
	return r.status
}

// RequestId returns a copy of requestId (section 5.19), or nil when the message
// has none: "The request id that was provided in the SignedUpdateFirmware.req
// that started this firmware update. This field is mandatory, unless the
// message was triggered by a TriggerMessage.req or the
// ExtendedTriggerMessage.req AND there is no firmware update ongoing."
func (r Req) RequestId() *types.Integer {
	return clone.Pointer(r.requestId)
}
