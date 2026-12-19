package signedupdatefirmware

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a SignedUpdateFirmware.req message (Security
// Whitepaper section 5.21). Build each typed field with its constructor in
// ocpp16types.
type ReqFields struct {
	// Retries is retries, integer, 0..1. Spec: "Optional. This specifies how
	// many times Charge Point must try to download the firmware before giving
	// up. If this field is not present, it is left to Charge Point to decide
	// how many times it wants to retry." Set it to nil to leave the field
	// absent.
	Retries *types.Integer
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charge Point to decide how long to wait
	// between attempts." Set it to nil to leave the field absent.
	RetryInterval *types.Integer
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this
	// request"
	RequestId types.Integer
	// Firmware is firmware, FirmwareType, 1..1. Spec: "Required. Specifies the
	// firmware to be updated on the Charge Point."
	Firmware types.FirmwareType
}

// Req is the SignedUpdateFirmware.req message of the OCPP 1.6 Security
// Whitepaper, sent by the Central System to the Charge Point.
//
// Fields: retries ([types.Integer], 0..1), retryInterval ([types.Integer],
// 0..1), requestId ([types.Integer], 1..1) and firmware ([types.FirmwareType],
// 1..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.21
// SignedUpdateFirmware.req.
type Req struct {
	retries       *types.Integer
	retryInterval *types.Integer
	requestId     types.Integer
	firmware      types.FirmwareType
}

// NewReq returns the SignedUpdateFirmware.req message with the given fields.
// The fields have no rule of their own in section 5.21, and a FirmwareType
// value, even the zero value, holds no field that breaks a rule, so NewReq
// returns no error.
func NewReq(fields ReqFields) Req {
	return Req{
		retries:       clone.Pointer(fields.Retries),
		retryInterval: clone.Pointer(fields.RetryInterval),
		requestId:     fields.RequestId,
		firmware:      fields.Firmware,
	}
}

// Retries returns a copy of retries (section 5.21), or nil when the message has
// none: "This specifies how many times Charge Point must try to download the
// firmware before giving up. If this field is not present, it is left to Charge
// Point to decide how many times it wants to retry."
func (r Req) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetryInterval returns a copy of retryInterval (section 5.21), or nil when the
// message has none: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charge Point to decide
// how long to wait between attempts."
func (r Req) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// RequestId returns requestId (section 5.21): "The Id of this request"
func (r Req) RequestId() types.Integer {
	return r.requestId
}

// Firmware returns firmware (section 5.21): "Specifies the firmware to be
// updated on the Charge Point."
func (r Req) Firmware() types.FirmwareType {
	return r.firmware
}
