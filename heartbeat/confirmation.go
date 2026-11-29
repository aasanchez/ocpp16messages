package heartbeat

import types "github.com/aasanchez/ocpp16types"

// ConfFields holds the fields of a Heartbeat.conf message (section 6.30).
// Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. This
	// contains the current time of the Central System."
	CurrentTime types.DateTime
}

// Conf is the OCPP 1.6 Heartbeat.conf message, sent by the Central System
// to the Charge Point in response to a Heartbeat.req message.
//
// Fields: currentTime ([types.DateTime], 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.30 Heartbeat.conf.
type Conf struct {
	currentTime types.DateTime
}

// NewConf returns the Heartbeat.conf message with the given fields. Section
// 6.30 adds no rule to the rules of dateTime, so NewConf returns no error.
func NewConf(fields ConfFields) Conf {
	return Conf{currentTime: fields.CurrentTime}
}

// CurrentTime returns currentTime (section 6.30): "This contains the current
// time of the Central System."
func (c Conf) CurrentTime() types.DateTime {
	return c.currentTime
}
