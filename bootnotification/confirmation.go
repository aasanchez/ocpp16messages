package bootnotification

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of BootNotification.conf in OCPP 1.6.
const sectionConf = "6.4"

// ConfFields holds the fields of a BootNotification.conf message (section
// 6.4). Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. This
	// contains the Central System’s current time."
	CurrentTime types.DateTime
	// Interval is interval, integer, 1..1. Spec: "Required. When
	// RegistrationStatus is Accepted, this contains the heartbeat interval in
	// seconds. If the Central System returns something other than Accepted,
	// the value of the interval field indicates the minimum wait time before
	// sending a next BootNotification request."
	Interval types.Integer
	// Status is status, RegistrationStatus, 1..1. Spec: "Required. This
	// contains whether the Charge Point has been registered within the System
	// Central."
	Status types.RegistrationStatus
}

// Conf is the OCPP 1.6 BootNotification.conf message, sent by the Central
// System to the Charge Point in response to a BootNotification.req message.
//
// Fields: currentTime ([types.DateTime], 1..1), interval ([types.Integer],
// 1..1) and status ([types.RegistrationStatus], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.4 BootNotification.conf.
type Conf struct {
	currentTime types.DateTime
	interval    types.Integer
	status      types.RegistrationStatus
}

// NewConf returns the BootNotification.conf message with the given fields,
// or a [*types.ValidationError] for the Field "status" if status is empty
// (it wraps [types.ErrEmptyValue]) or not a value of RegistrationStatus (it
// wraps [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "RegistrationStatus", fields.Status, sectionConf, "7.38",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		currentTime: fields.CurrentTime,
		interval:    fields.Interval,
		status:      fields.Status,
	}, nil
}

// CurrentTime returns currentTime (section 6.4): "This contains the Central
// System’s current time."
func (c Conf) CurrentTime() types.DateTime {
	return c.currentTime
}

// Interval returns interval (section 6.4): "When RegistrationStatus is
// Accepted, this contains the heartbeat interval in seconds. If the Central
// System returns something other than Accepted, the value of the interval
// field indicates the minimum wait time before sending a next BootNotification
// request."
func (c Conf) Interval() types.Integer {
	return c.interval
}

// Status returns status (section 6.4): "This contains whether the Charge Point
// has been registered within the System Central."
func (c Conf) Status() types.RegistrationStatus {
	return c.status
}
