package diagnosticsstatusnotification

// Conf is the OCPP 1.6 DiagnosticsStatusNotification.conf message, sent by the
// Central System to the Charge Point in response to a
// DiagnosticsStatusNotification.req message. Section 6.18: "No fields are
// defined."
//
// Spec: OCPP 1.6 Edition 2, section 6.18 DiagnosticsStatusNotification.conf.
type Conf struct{}

// NewConf returns the DiagnosticsStatusNotification.conf message. The message
// has no fields, so NewConf takes no fields and returns no error.
func NewConf() Conf {
	return Conf{}
}
