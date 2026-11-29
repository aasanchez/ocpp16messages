package metervalues

// Conf is the OCPP 1.6 MeterValues.conf message, sent by the Central System
// to the Charge Point in response to a MeterValues.req message. Section
// 6.32: "No fields are defined."
//
// Spec: OCPP 1.6 Edition 2, section 6.32 MeterValues.conf.
type Conf struct{}

// NewConf returns the MeterValues.conf message. The message has no fields,
// so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
