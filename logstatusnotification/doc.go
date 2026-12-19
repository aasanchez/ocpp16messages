// Package logstatusnotification implements the LogStatusNotification messages
// of the OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J",
// Edition 4.
//
// # Use case
//
// LogStatusNotification.req tells the Central System the status of a log upload
// that a GetLog.req started. The Central System answers with
// LogStatusNotification.conf, which has no fields.
//
// The message belongs to use case N01 (Retrieve Log Information) of the
// Security Whitepaper, section 2. Rules there include:
//
//   - N01.FR.08: When uploading a log document is started, the Charge Point
//     SHALL send a LogStatusNotification.req with status Uploading.
//   - N01.FR.09: When a log document is uploaded successfully, the Charge Point
//     SHALL send a LogStatusNotification.req with status Uploaded.
//   - N01.FR.12: The field requestId in LogStatusNotification.req is mandatory,
//     unless the message was triggered by an ExtendedTriggerMessage.req AND
//     there is no log upload ongoing.
//
// Section 5.13 gives requestId the cardinality 0..1. N01.FR.12 depends on why
// the Charge Point sent the message, which a message value does not hold, so
// this package does not check it.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build LogStatusNotification.req with [NewReq] and [ReqFields]. NewReq returns
// an error if status is not a value of UploadLogStatusEnumType (section 6.19).
// LogStatusNotification.conf has no fields: build it with [NewConf], which
// takes no arguments.
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package logstatusnotification
