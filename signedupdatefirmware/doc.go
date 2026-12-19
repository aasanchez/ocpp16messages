// Package signedupdatefirmware implements the SignedUpdateFirmware messages of
// the OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition
// 4.
//
// # Use case
//
// SignedUpdateFirmware.req asks the Charge Point to download and install signed
// firmware. It carries the firmware location, the signing certificate and the
// signature. The Charge Point answers with SignedUpdateFirmware.conf, and then
// reports the progress with SignedFirmwareStatusNotification.req. It is the
// OCPP 2.0.1 UpdateFirmwareRequest, renamed because UpdateFirmware.req already
// exists in OCPP 1.6.
//
// The message belongs to use case L01 (Secure Firmware Update) of the Security
// Whitepaper, section 2. Rules there include:
//
//   - L01.FR.11: For security purposes the Central System SHALL include the
//     Firmware Signing certificate (see Keys used in OCPP) in the
//     SignedUpdateFirmware.req.
//   - L01.FR.23: When the Charge Point receives an SignedUpdateFirmware.req,
//     the Charge Point SHALL validate the certificate before accepting the
//     message.
//   - L01.FR.24: If the certificate is invalid, the Charge Point SHALL respond
//     with SignedUpdateFirmware.conf (status=InvalidCertificate).
//
// Section 5.21 gives retries and retryInterval the type integer with no other
// rule, so this package accepts any signed 32-bit value for them.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build SignedUpdateFirmware.req with [NewReq] and [ReqFields]. Section 5.21
// states no rule for its fields, and a FirmwareType value, even the zero value,
// holds no field that breaks a rule, so NewReq returns no error. Build
// SignedUpdateFirmware.conf with [NewConf] and [ConfFields]. NewConf returns an
// error if status is not a value of UpdateFirmwareStatusEnumType (section
// 6.18).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package signedupdatefirmware
