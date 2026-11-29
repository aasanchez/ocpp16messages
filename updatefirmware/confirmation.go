package updatefirmware

// Conf is the OCPP 1.6 UpdateFirmware.conf message, sent by the Charge Point
// to the Central System in response to an UpdateFirmware.req message. Section
// 6.56: "No fields are defined."
//
// Spec: OCPP 1.6 Edition 2, section 6.56 UpdateFirmware.conf.
type Conf struct{}

// NewConf returns the UpdateFirmware.conf message. The message has no fields,
// so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
