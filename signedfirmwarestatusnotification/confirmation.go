package signedfirmwarestatusnotification

// Conf is the SignedFirmwareStatusNotification.conf message of the OCPP 1.6
// Security Whitepaper, sent by the Central System to the Charge Point in
// response to a SignedFirmwareStatusNotification.req message. Section 5.20: "No
// fields are defined."
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.20
// SignedFirmwareStatusNotification.conf.
type Conf struct{}

// NewConf returns the SignedFirmwareStatusNotification.conf message. The
// message has no fields, so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
