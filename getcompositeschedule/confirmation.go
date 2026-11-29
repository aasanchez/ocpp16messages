package getcompositeschedule

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of GetCompositeSchedule.conf in OCPP 1.6.
const sectionConf = "6.22"

// ConfFields holds the fields of a GetCompositeSchedule.conf message (section
// 6.22). Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// Status is status, GetCompositeScheduleStatus, 1..1. Spec: "Required.
	// Status of the request. The Charge Point will indicate if it was able to
	// process the request"
	Status types.GetCompositeScheduleStatus
	// ConnectorId is connectorId, integer, 0..1. Spec: "Optional. The charging
	// schedule contained in this notification applies to a Connector."
	ConnectorId *types.Integer
	// ScheduleStart is scheduleStart, dateTime, 0..1. Spec: "Optional. Time.
	// Periods contained in the charging profile are relative to this point in
	// time. If status is "Rejected", this field may be absent."
	ScheduleStart *types.DateTime
	// ChargingSchedule is chargingSchedule, ChargingSchedule, 0..1. Spec:
	// "Optional. Planned Composite Charging Schedule, the energy consumption
	// over time. Always relative to ScheduleStart. If status is "Rejected",
	// this field may be absent."
	ChargingSchedule *types.ChargingSchedule
}

// Conf is the OCPP 1.6 GetCompositeSchedule.conf message, sent by the Charge
// Point to the Central System in response to a GetCompositeSchedule.req
// message.
//
// Fields: status ([types.GetCompositeScheduleStatus], 1..1), connectorId
// ([types.Integer], 0..1), scheduleStart ([types.DateTime], 0..1) and
// chargingSchedule ([types.ChargingSchedule], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.22 GetCompositeSchedule.conf.
type Conf struct {
	status           types.GetCompositeScheduleStatus
	connectorId      *types.Integer
	scheduleStart    *types.DateTime
	chargingSchedule *types.ChargingSchedule
}

// NewConf returns the GetCompositeSchedule.conf message with the given
// fields. It returns an error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of GetCompositeScheduleStatus (the error wraps [types.ErrInvalidValue]).
//   - chargingSchedule is present and was not built by
//     [types.NewChargingSchedule], such as the zero value
//     types.ChargingSchedule{}. The Field of the error starts with
//     "chargingSchedule", such as "chargingSchedule.chargingRateUnit".
func NewConf(fields ConfFields) (Conf, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status", "GetCompositeScheduleStatus", fields.Status,
			sectionConf, "7.26",
		),
		checkChargingSchedule(fields.ChargingSchedule),
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status:           fields.Status,
		connectorId:      clone.Pointer(fields.ConnectorId),
		scheduleStart:    clone.Pointer(fields.ScheduleStart),
		chargingSchedule: clone.Pointer(fields.ChargingSchedule),
	}, nil
}

// checkChargingSchedule checks a chargingSchedule that the message has with
// the rules of ChargingSchedule (section 7.13).
func checkChargingSchedule(schedule *types.ChargingSchedule) error {
	if schedule == nil {
		return nil
	}

	return check.InField("chargingSchedule", check.ChargingSchedule(*schedule))
}

// Status returns status (section 6.22): "Status of the request. The Charge
// Point will indicate if it was able to process the request"
func (c Conf) Status() types.GetCompositeScheduleStatus {
	return c.status
}

// ConnectorId returns a copy of connectorId (section 6.22), or nil when the
// message has none: "The charging schedule contained in this notification
// applies to a Connector."
func (c Conf) ConnectorId() *types.Integer {
	return clone.Pointer(c.connectorId)
}

// ScheduleStart returns a copy of scheduleStart (section 6.22), or nil when
// the message has none: "Time. Periods contained in the charging profile are
// relative to this point in time. If status is "Rejected", this field may be
// absent."
func (c Conf) ScheduleStart() *types.DateTime {
	return clone.Pointer(c.scheduleStart)
}

// ChargingSchedule returns a copy of chargingSchedule (section 6.22), or nil
// when the message has none: "Planned Composite Charging Schedule, the energy
// consumption over time. Always relative to ScheduleStart. If status is
// "Rejected", this field may be absent."
func (c Conf) ChargingSchedule() *types.ChargingSchedule {
	return clone.Pointer(c.chargingSchedule)
}
