package logstatusnotification

// Conf is the LogStatusNotification.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Central System to the Charge Point in response to a
// LogStatusNotification.req message. Section 5.14: "No fields are defined."
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.14
// LogStatusNotification.conf.
type Conf struct{}

// NewConf returns the LogStatusNotification.conf message. The message has no
// fields, so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
