// Package getdiagnostics implements the Open Charge Point Protocol (OCPP) 1.6
// GetDiagnostics message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request diagnostic information from a Charge Point
// by sending GetDiagnostics.req, including a location for uploading the data
// and optional begin and end timestamps.
//
// If diagnostic information is available, the Charge Point SHALL respond
// with GetDiagnostics.conf containing the name of the file to be uploaded.
// Only a single diagnostics file SHALL be uploaded, and its format is not
// prescribed.
//
// If no diagnostic information is available, the response SHALL NOT include
// a file name.
//
// During the upload, the Charge Point MUST send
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
// Build GetDiagnostics.req with [NewReq] and [ReqFields]. The location is a
// plain string, because its spec type is anyURI and section 6.25 gives no other
// rule. Build GetDiagnostics.conf with [NewConf] and [ConfFields]. Neither
// constructor returns an error, because sections 6.25 and 6.26 have no rule
// that the field types do not already enforce.
package getdiagnostics
