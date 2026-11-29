package getcompositeschedule

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a GetCompositeSchedule.req message (section
// 6.21). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer, 1..1. Spec: "Required. The ID of
	// the Connector for which the schedule is requested. When ConnectorId=0,
	// the Charge Point will calculate the expected consumption for the grid
	// connection."
	ConnectorId types.Integer
	// Duration is duration, integer, 1..1. Spec: "Required. Time in seconds.
	// length of requested schedule"
	Duration types.Integer
	// ChargingRateUnit is chargingRateUnit, ChargingRateUnitType, 0..1. Spec:
	// "Optional. Can be used to force a power or current profile"
	ChargingRateUnit *types.ChargingRateUnitType
}

// Req is the OCPP 1.6 GetCompositeSchedule.req message, sent by the Central
// System to the Charge Point.
//
// Fields: connectorId ([types.Integer], 1..1), duration ([types.Integer],
// 1..1) and chargingRateUnit ([types.ChargingRateUnitType], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.21 GetCompositeSchedule.req.
type Req struct {
	connectorId      types.Integer
	duration         types.Integer
	chargingRateUnit *types.ChargingRateUnitType
}

// NewReq returns the GetCompositeSchedule.req message with the given fields,
// or a [*types.ValidationError] for the Field "chargingRateUnit" if
// chargingRateUnit is present and is not a value of ChargingRateUnitType
// (section 7.12). The error wraps [types.ErrEmptyValue] for an empty value
// and [types.ErrInvalidValue] for any other text.
func NewReq(fields ReqFields) (Req, error) {
	err := check.OptionalEnum(
		"chargingRateUnit", "ChargingRateUnitType", fields.ChargingRateUnit,
		"7.12",
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:      fields.ConnectorId,
		duration:         fields.Duration,
		chargingRateUnit: clone.Pointer(fields.ChargingRateUnit),
	}, nil
}

// ConnectorId returns connectorId (section 6.21): "The ID of the Connector for
// which the schedule is requested. When ConnectorId=0, the Charge Point will
// calculate the expected consumption for the grid connection."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// Duration returns duration (section 6.21): "Time in seconds. length of
// requested schedule"
func (r Req) Duration() types.Integer {
	return r.duration
}

// ChargingRateUnit returns a copy of chargingRateUnit (section 6.21), or nil
// when the message has none: "Can be used to force a power or current profile"
func (r Req) ChargingRateUnit() *types.ChargingRateUnitType {
	return clone.Pointer(r.chargingRateUnit)
}
