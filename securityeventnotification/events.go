package securityeventnotification

// The security events of section 8 of the Security Whitepaper. The section
// calls them the currently known security events: the list is open, so NewReq
// accepts any printable ASCII type of at most 50 characters. The CRITICAL
// column of section 8 says if the Charge Point should push the event to the
// Central System (use case A04).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 8.
const (
	// EventFirmwareUpdated is the security event FirmwareUpdated: "The Charge
	// Point firmware is updated". Critical: Yes.
	EventFirmwareUpdated = "FirmwareUpdated"

	// EventFailedToAuthenticateAtCentralSystem is the security event
	// FailedToAuthenticateAtCentralSystem: "The authentication credentials
	// provided by the Charge Point were rejected by the Central System".
	// Critical: No.
	EventFailedToAuthenticateAtCentralSystem = "FailedToAuthenticateAtCentralSystem" //nolint:revive // The spec name.

	// EventCentralSystemFailedToAuthenticate is the security event
	// CentralSystemFailedToAuthenticate: "The authentication credentials
	// provided by the Central System were rejected by the Charge Point".
	// Critical: No.
	EventCentralSystemFailedToAuthenticate = "CentralSystemFailedToAuthenticate"

	// EventSettingSystemTime is the security event SettingSystemTime: "The
	// system time on the Charge Point was changed". Critical: Yes.
	EventSettingSystemTime = "SettingSystemTime"

	// EventStartupOfTheDevice is the security event StartupOfTheDevice: "The
	// Charge Point has booted". Critical: Yes.
	EventStartupOfTheDevice = "StartupOfTheDevice"

	// EventResetOrReboot is the security event ResetOrReboot: "The Charge Point
	// was rebooted or reset". Critical: Yes.
	EventResetOrReboot = "ResetOrReboot"

	// EventSecurityLogWasCleared is the security event SecurityLogWasCleared:
	// "The security log was cleared". Critical: Yes.
	EventSecurityLogWasCleared = "SecurityLogWasCleared"

	// EventReconfigurationOfSecurityParameters is the security event
	// ReconfigurationOfSecurityParameters: "Security parameters, such as keys
	// or the security profile used, were changed". Critical: No.
	EventReconfigurationOfSecurityParameters = "ReconfigurationOfSecurityParameters" //nolint:revive // The spec name.

	// EventMemoryExhaustion is the security event MemoryExhaustion: "The Flash
	// or RAM memory of the Charge Point is getting full". Critical: Yes.
	EventMemoryExhaustion = "MemoryExhaustion"

	// EventInvalidMessages is the security event InvalidMessages: "The Charge
	// Point has received messages that are not valid OCPP messages, if signed
	// messages, signage invalid/incorrect". Critical: No.
	EventInvalidMessages = "InvalidMessages"

	// EventAttemptedReplayAttacks is the security event AttemptedReplayAttacks:
	// "The Charge Point has received a replayed message (other than the Central
	// System trying to resend a message because it there was for example a
	// network problem)". Critical: No.
	EventAttemptedReplayAttacks = "AttemptedReplayAttacks"

	// EventTamperDetectionActivated is the security event
	// TamperDetectionActivated: "The physical tamper detection sensor was
	// triggered". Critical: Yes.
	EventTamperDetectionActivated = "TamperDetectionActivated"

	// EventInvalidFirmwareSignature is the security event
	// InvalidFirmwareSignature: "The firmware signature is not valid".
	// Critical: No.
	EventInvalidFirmwareSignature = "InvalidFirmwareSignature"

	// EventInvalidFirmwareSigningCertificate is the security event
	// InvalidFirmwareSigningCertificate: "The certificate used to verify the
	// firmware signature is not valid". Critical: Yes.
	EventInvalidFirmwareSigningCertificate = "InvalidFirmwareSigningCertificate"

	// EventInvalidCentralSystemCertificate is the security event
	// InvalidCentralSystemCertificate: "The certificate that the Central System
	// uses was not valid or could not be verified". Critical: Yes.
	EventInvalidCentralSystemCertificate = "InvalidCentralSystemCertificate"

	// EventInvalidChargePointCertificate is the security event
	// InvalidChargePointCertificate: "The certificate sent to the Charge Point
	// using the SignCertificate.conf message is not a valid certificate".
	// Critical: Yes.
	EventInvalidChargePointCertificate = "InvalidChargePointCertificate"

	// EventInvalidTLSVersion is the security event InvalidTLSVersion: "The TLS
	// version used by the Central System is lower than 1.2 and is not allowed
	// by the security specification". Critical: Yes.
	EventInvalidTLSVersion = "InvalidTLSVersion"

	// EventInvalidTLSCipherSuite is the security event InvalidTLSCipherSuite:
	// "The Central System did only allow connections using TLS cipher suites
	// that are not allowed by the security specification". Critical: Yes.
	EventInvalidTLSCipherSuite = "InvalidTLSCipherSuite"

	// EventMaintenanceLoginAccepted is the security event
	// MaintenanceLoginAccepted: "Successful login to the local maintenance
	// interface. It is recommended to include information like the user
	// identification and the origin of the login attempt, which can be an
	// ip-address or a touch screen for example, to the techInfo field. For this
	// the following format is strongly recommended: "{"user": "…", "origin":
	// "…"}"". Critical: Yes.
	EventMaintenanceLoginAccepted = "MaintenanceLoginAccepted"

	// EventMaintenanceLoginFailed is the security event MaintenanceLoginFailed:
	// "Failed login attempt to the local maintenance interface. It is
	// recommended to include information like the user identification and the
	// origin of the login attempt, which can be an ip-address or a touch screen
	// for example, to the techInfo field. For this the following format is
	// strongly recommended: "{"user": "…", "origin": "…"}"". Critical: Yes.
	EventMaintenanceLoginFailed = "MaintenanceLoginFailed"

	// EventDiscardedRenewedClientCertificate is the security event
	// DiscardedRenewedClientCertificate: "The Charge Point discarded the
	// renewed client certificate, because it was unable to successfully
	// establish a connection using it.". Critical: Yes.
	EventDiscardedRenewedClientCertificate = "DiscardedRenewedClientCertificate"
)
