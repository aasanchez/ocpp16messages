package bootnotification

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a BootNotification.req message (section 6.3).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ChargeBoxSerialNumber is chargeBoxSerialNumber, CiString25Type, 0..1.
	// Spec: "Optional. This contains a value that identifies the serial number
	// of the Charge Box inside the Charge Point. Deprecated, will be removed
	// in future version"
	ChargeBoxSerialNumber *types.CiString25Type
	// ChargePointModel is chargePointModel, CiString20Type, 1..1. Spec:
	// "Required. This contains a value that identifies the model of the
	// ChargePoint."
	ChargePointModel types.CiString20Type
	// ChargePointSerialNumber is chargePointSerialNumber, CiString25Type,
	// 0..1. Spec: "Optional. This contains a value that identifies the serial
	// number of the Charge Point."
	ChargePointSerialNumber *types.CiString25Type
	// ChargePointVendor is chargePointVendor, CiString20Type, 1..1. Spec:
	// "Required. This contains a value that identifies the vendor of the
	// ChargePoint."
	ChargePointVendor types.CiString20Type
	// FirmwareVersion is firmwareVersion, CiString50Type, 0..1. Spec:
	// "Optional. This contains the firmware version of the Charge Point."
	FirmwareVersion *types.CiString50Type
	// Iccid is iccid, CiString20Type, 0..1. Spec: "Optional. This contains the
	// ICCID of the modem’s SIM card."
	Iccid *types.CiString20Type
	// Imsi is imsi, CiString20Type, 0..1. Spec: "Optional. This contains the
	// IMSI of the modem’s SIM card."
	Imsi *types.CiString20Type
	// MeterSerialNumber is meterSerialNumber, CiString25Type, 0..1. Spec:
	// "Optional. This contains the serial number of the main electrical meter
	// of the Charge Point."
	MeterSerialNumber *types.CiString25Type
	// MeterType is meterType, CiString25Type, 0..1. Spec: "Optional. This
	// contains the type of the main electrical meter of the Charge Point."
	MeterType *types.CiString25Type
}

// Req is the OCPP 1.6 BootNotification.req message, sent by the Charge Point
// to the Central System after start-up.
//
// Fields: chargeBoxSerialNumber ([types.CiString25Type], 0..1),
// chargePointModel ([types.CiString20Type], 1..1), chargePointSerialNumber
// ([types.CiString25Type], 0..1), chargePointVendor ([types.CiString20Type],
// 1..1), firmwareVersion ([types.CiString50Type], 0..1), iccid
// ([types.CiString20Type], 0..1), imsi ([types.CiString20Type], 0..1),
// meterSerialNumber ([types.CiString25Type], 0..1) and meterType
// ([types.CiString25Type], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.3 BootNotification.req.
type Req struct {
	chargeBoxSerialNumber   *types.CiString25Type
	chargePointModel        types.CiString20Type
	chargePointSerialNumber *types.CiString25Type
	chargePointVendor       types.CiString20Type
	firmwareVersion         *types.CiString50Type
	iccid                   *types.CiString20Type
	imsi                    *types.CiString20Type
	meterSerialNumber       *types.CiString25Type
	meterType               *types.CiString25Type
}

// NewReq returns the BootNotification.req message with the given fields.
// Section 6.3 adds no rule to the rules of the CiString types, so NewReq
// returns no error.
func NewReq(fields ReqFields) Req {
	return Req{
		chargeBoxSerialNumber:   clone.Pointer(fields.ChargeBoxSerialNumber),
		chargePointModel:        fields.ChargePointModel,
		chargePointSerialNumber: clone.Pointer(fields.ChargePointSerialNumber),
		chargePointVendor:       fields.ChargePointVendor,
		firmwareVersion:         clone.Pointer(fields.FirmwareVersion),
		iccid:                   clone.Pointer(fields.Iccid),
		imsi:                    clone.Pointer(fields.Imsi),
		meterSerialNumber:       clone.Pointer(fields.MeterSerialNumber),
		meterType:               clone.Pointer(fields.MeterType),
	}
}

// ChargeBoxSerialNumber returns a copy of chargeBoxSerialNumber (section 6.3),
// or nil when the message has none: "This contains a value that identifies the
// serial number of the Charge Box inside the Charge Point. Deprecated, will be
// removed in future version"
func (r Req) ChargeBoxSerialNumber() *types.CiString25Type {
	return clone.Pointer(r.chargeBoxSerialNumber)
}

// ChargePointModel returns chargePointModel (section 6.3): "This contains a
// value that identifies the model of the ChargePoint."
func (r Req) ChargePointModel() types.CiString20Type {
	return r.chargePointModel
}

// ChargePointSerialNumber returns a copy of chargePointSerialNumber (section
// 6.3), or nil when the message has none: "This contains a value that
// identifies the serial number of the Charge Point."
func (r Req) ChargePointSerialNumber() *types.CiString25Type {
	return clone.Pointer(r.chargePointSerialNumber)
}

// ChargePointVendor returns chargePointVendor (section 6.3): "This contains a
// value that identifies the vendor of the ChargePoint."
func (r Req) ChargePointVendor() types.CiString20Type {
	return r.chargePointVendor
}

// FirmwareVersion returns a copy of firmwareVersion (section 6.3), or nil when
// the message has none: "This contains the firmware version of the Charge
// Point."
func (r Req) FirmwareVersion() *types.CiString50Type {
	return clone.Pointer(r.firmwareVersion)
}

// Iccid returns a copy of iccid (section 6.3), or nil when the message has
// none: "This contains the ICCID of the modem’s SIM card."
func (r Req) Iccid() *types.CiString20Type {
	return clone.Pointer(r.iccid)
}

// Imsi returns a copy of imsi (section 6.3), or nil when the message has none:
// "This contains the IMSI of the modem’s SIM card."
func (r Req) Imsi() *types.CiString20Type {
	return clone.Pointer(r.imsi)
}

// MeterSerialNumber returns a copy of meterSerialNumber (section 6.3), or nil
// when the message has none: "This contains the serial number of the main
// electrical meter of the Charge Point."
func (r Req) MeterSerialNumber() *types.CiString25Type {
	return clone.Pointer(r.meterSerialNumber)
}

// MeterType returns a copy of meterType (section 6.3), or nil when the message
// has none: "This contains the type of the main electrical meter of the Charge
// Point."
func (r Req) MeterType() *types.CiString25Type {
	return clone.Pointer(r.meterType)
}
