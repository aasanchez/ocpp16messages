// Package firmwarestatusnotification implements the Open Charge Point Protocol
// (OCPP) 1.6 FirmwareStatusNotification message for EV charging.
//
// # Handling Rules
//
// A Charge Point SHALL inform the Central System about the progress of a
// firmware update by sending FirmwareStatusNotification.req messages.
//
// These notifications report the status of firmware download and
// installation initiated by the Central System via FirmwareUpdate.req.
//
// The Charge Point SHALL only send status Idle after receiving a
// TriggerMessage for FirmwareStatusNotification and when it is not
// actively downloading or installing firmware.
//
// Upon receipt of FirmwareStatusNotification.req, the Central System
// SHALL respond with FirmwareStatusNotification.conf.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build FirmwareStatusNotification.req with [NewReq] and [ReqFields]. NewReq
// returns an error if status is not a value of FirmwareStatus (section 7.25).
// FirmwareStatusNotification.conf has no fields (section 6.20): build it with
// [NewConf], which takes no arguments.
package firmwarestatusnotification
