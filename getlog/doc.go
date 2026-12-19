// Package getlog implements the GetLog messages of the OCPP 1.6 Security
// Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.
//
// # Use case
//
// GetLog.req asks the Charge Point to upload a log file, its security log or
// its diagnostics log, to the location in log.remoteLocation. The Charge Point
// answers with GetLog.conf, and then reports the progress of the upload with
// LogStatusNotification.req.
//
// The message belongs to use case N01 (Retrieve Log Information) of the
// Security Whitepaper, section 2. Rules there include:
//
//   - N01.FR.01: Upon receipt of a GetLog.req AND if the requested log
//     information is available, the Charge Point SHALL respond with a
//     GetLog.conf stating the name of the file and status Accepted.
//   - N01.FR.07: Every LogStatusNotification.req that is sent for the upload of
//     a specific log SHALL contain the same requestId as the GetLog.req that
//     started this log upload.
//   - N01.FR.11: When a Charge Point is uploading a log file AND the Charge
//     Point receives a new GetLog.req, the Charge Point SHOULD cancel the
//     ongoing log file upload AND respond with status AcceptedCanceled.
//
// Section 5.9 gives retries and retryInterval the type integer with no other
// rule, so this package accepts any signed 32-bit value for them.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build GetLog.req with [NewReq] and [ReqFields]. NewReq returns an error if
// logType is not a value of LogEnumType (section 6.13). A LogParametersType
// value, even the zero value, holds no field that breaks a rule, so log needs
// no check here. Build GetLog.conf with [NewConf] and [ConfFields]. NewConf
// returns an error if status is not a value of LogStatusEnumType (section
// 6.15), or if filename has more than 255 characters (string[0..255], section
// 5.10).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package getlog
