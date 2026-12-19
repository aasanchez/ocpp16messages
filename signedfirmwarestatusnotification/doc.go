// Package signedfirmwarestatusnotification implements the
// SignedFirmwareStatusNotification messages of the OCPP 1.6 Security
// Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.
//
// # Use case
//
// SignedFirmwareStatusNotification.req tells the Central System the progress of
// a firmware update that a SignedUpdateFirmware.req started. The Central System
// answers with SignedFirmwareStatusNotification.conf, which has no fields. It
// is the OCPP 2.0.1 FirmwareStatusNotificationRequest, renamed because
// FirmwareStatusNotification.req already exists in OCPP 1.6.
//
// The message belongs to use case L01 (Secure Firmware Update) of the Security
// Whitepaper, section 2. Rules there include:
//
//   - L01.FR.01: Whenever the Charge Point enters a new state in the firmware
//     update process, the Charge Point SHALL send a
//     SignedFirmwareStatusNotification.req message to the Central System with
//     this new status.
//   - L01.FR.10: Every SignedFirmwareStatusNotification.req that is sent for a
//     specific firmware update SHALL contain the same requestId as the
//     SignedUpdateFirmware.req that started this firmware update.
//   - L01.FR.21: The field requestId in SignedFirmwareStatusNotification.req is
//     mandatory, unless status = Idle.
//
// Section 5.19 gives requestId the cardinality 0..1 and says when it is
// mandatory: unless a trigger message caused the notification and no firmware
// update is ongoing. That depends on why the Charge Point sent the message,
// which a message value does not hold, so this package does not check it.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build SignedFirmwareStatusNotification.req with [NewReq] and [ReqFields].
// NewReq returns an error if status is not a value of FirmwareStatusEnumType
// (section 6.8). SignedFirmwareStatusNotification.conf has no fields: build it
// with [NewConf], which takes no arguments.
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package signedfirmwarestatusnotification
