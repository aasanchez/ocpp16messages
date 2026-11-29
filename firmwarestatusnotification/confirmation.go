package firmwarestatusnotification

// Conf is the OCPP 1.6 FirmwareStatusNotification.conf message, sent by the
// Central System to the Charge Point in response to a
// FirmwareStatusNotification.req message. Section 6.20: "No fields are
// defined."
//
// Spec: OCPP 1.6 Edition 2, section 6.20 FirmwareStatusNotification.conf.
type Conf struct{}

// NewConf returns the FirmwareStatusNotification.conf message. The message has
// no fields, so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
