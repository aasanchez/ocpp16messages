// Package extendedtriggermessage implements the ExtendedTriggerMessage messages
// of the OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J",
// Edition 4.
//
// # Use case
//
// ExtendedTriggerMessage.req asks the Charge Point to send a message now, for
// example a SignCertificate.req or a LogStatusNotification.req. The Charge
// Point answers with ExtendedTriggerMessage.conf. It is the OCPP 2.0.1
// TriggerMessageRequest, renamed because TriggerMessage.req already exists in
// OCPP 1.6.
//
// Use cases of the Security Whitepaper, section 2, that use it include:
//
//   - A02.FR.02: After sending a ExtendedTriggerMessage.conf, the Charge Point
//     SHALL generate a new public / private key pair.
//   - N01.FR.12: The field requestId in LogStatusNotification.req is mandatory,
//     unless the message was triggered by an ExtendedTriggerMessage.req AND
//     there is no log upload ongoing.
//   - L01.FR.28: If the Charge Point receives a ExtendedTriggerMessage.req for
//     FirmwareStatusNotification AND the last sent
//     SignedFirmwareStatusNotification.req had status = Installed, the Charge
//     Point SHALL return a SignedFirmwareStatusNotification.req with status =
//     Idle.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build ExtendedTriggerMessage.req with [NewReq] and [ReqFields]. NewReq
// returns an error if requestedMessage is not a value of MessageTriggerEnumType
// (section 6.16), or if connectorId is present and not greater than 0 (integer
// connectorId > 0, section 5.5). Build ExtendedTriggerMessage.conf with
// [NewConf] and [ConfFields]. NewConf returns an error if status is not a value
// of TriggerMessageStatusEnumType (section 6.17).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package extendedtriggermessage
