// Package diagnosticsstatusnotification implements the Open Charge Point
// Protocol (OCPP) 1.6 DiagnosticsStatusNotification message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request diagnostic information from a Charge Point
// by sending a GetDiagnostics.req, including a location where the diagnostics
// data MUST be uploaded and optional begin and end timestamps.
//
// Upon receipt, if diagnostic information is available, the Charge Point
// SHALL respond with GetDiagnostics.conf containing the name of the file
// that will be uploaded. A single diagnostics file SHALL be uploaded and
// its format is not prescribed.
//
// If no diagnostics information is available, the response SHALL NOT
// include a file name.
//
// During the upload process, the Charge Point MUST send
// DiagnosticsStatusNotification.req messages to keep the Central System
// informed of the upload status.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build DiagnosticsStatusNotification.req with [NewReq] and [ReqFields]. NewReq
// returns an error if status is not a value of DiagnosticsStatus (section
// 7.24). DiagnosticsStatusNotification.conf has no fields (section 6.18): build
// it with [NewConf], which takes no arguments.
package diagnosticsstatusnotification
