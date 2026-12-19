package securityeventnotification

// Conf is the SecurityEventNotification.conf message of the OCPP 1.6 Security
// Whitepaper, sent by the Central System to the Charge Point in response to a
// SecurityEventNotification.req message. Section 5.16: "No fields are defined."
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.16
// SecurityEventNotification.conf.
type Conf struct{}

// NewConf returns the SecurityEventNotification.conf message. The message has
// no fields, so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
