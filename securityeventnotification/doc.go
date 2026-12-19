// Package securityeventnotification implements the SecurityEventNotification
// messages of the OCPP 1.6 Security Whitepaper, "Improved security for OCPP
// 1.6-J", Edition 4.
//
// # Use case
//
// SecurityEventNotification.req tells the Central System that a security event
// happened on the Charge Point. The Central System answers with
// SecurityEventNotification.conf, which has no fields.
//
// The message belongs to use case A04 (Security Event Notification) of the
// Security Whitepaper, section 2. Rules there include:
//
//   - A04.FR.01: When a critical security event happens, the Charge Point SHALL
//     inform the Central System of the security events by sending a
//     SecurityEventNotification.req, to the Central System.
//   - A04.FR.03: The Central System SHALL confirm the receipt of the
//     notification using the SecurityEventNotification.conf message.
//
// Section 8 lists the security events that are known today. The list is open:
// section 5.15 describes type as a type of the security event (see list of
// currently known security events), and gives it the field type string[50]. The
// constants of this package name the events of section 8. This package does not
// check type against them, so a Charge Point can report an event that the list
// does not hold.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build SecurityEventNotification.req with [NewReq] and [ReqFields]. NewReq
// returns an error if type has more than 50 characters (string[50], section
// 5.15), or if techInfo has more than 255 characters (string[0..255], section
// 5.15). SecurityEventNotification.conf has no fields: build it with [NewConf],
// which takes no arguments.
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package securityeventnotification
