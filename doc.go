// Package ocpp16messages provides Open Charge Point Protocol (OCPP) 1.6 message
// constructors and validation for Charge Points (EVSE) and Central Systems
// (CSMS/backends). It offers typed constructors for the messages of all 28
// OCPP 1.6 operations of chapter 6 (Messages), and for the messages of the
// "Improved security for OCPP 1.6-J" whitepaper (Edition 4).
//
// Keywords: OCPP 1.6, Open Charge Point Protocol, EV charging, EVSE, CSMS,
// Charge Point, Central System, MeterValues, Authorize, BootNotification.
//
// The fields of each message use the types of chapter 7 (Types) from
// [github.com/aasanchez/ocpp16types]: CiString types (printable ASCII up to a
// maximum length; an empty value is valid), DateTime (RFC 3339; any time zone
// offset is accepted and the value is stored in UTC) and Integer (signed
// 32-bit values). This module adds only the rules that chapter 6 states for a
// message field, such as "integer connectorId >= 0". Constructors return
// errors for invalid input and never panic. The returned errors are
// [*github.com/aasanchez/ocpp16types.ValidationError] values joined with
// [errors.Join].
//
// # Messages
//
// Each message is an immutable value with unexported fields and one accessor
// for each field of the spec, in the spec spelling, such as IdTag. Build a
// message with NewReq or NewConf and a ReqFields or ConfFields struct that
// holds the typed values of ocpp16types. An optional field is a pointer, and
// nil means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies, so a message is safe
// to share between goroutines.
//
// A constructor returns an error only when chapter 6 gives the message a
// rule to check, for example a required enumeration or "integer connectorId
// >= 0". A message without such a rule, such as Authorize.req, has a
// constructor without an error. A message without fields, such as
// Heartbeat.req, has a constructor without arguments.
//
// All message packages use this API.
//
// Example:
//
//	package main
//
//	import (
//		"fmt"
//
//		"github.com/aasanchez/ocpp16messages/authorize"
//		types "github.com/aasanchez/ocpp16types"
//	)
//
//	func main() {
//		idTag, err := types.NewCiString20Type("RFID-ABC123")
//		if err != nil {
//			fmt.Println(err)
//
//			return
//		}
//
//		req := authorize.NewReq(authorize.ReqFields{
//			IdTag: types.NewIdToken(idTag),
//		})
//		fmt.Println(req.IdTag())
//	}
//
// # Security Whitepaper
//
// The messages of "Improved security for OCPP 1.6-J", Edition 4 (section 5,
// Messages) have their own packages, with the same API. They use the types of
// section 6 (Datatypes) of the whitepaper, which ocpp16types holds. Their
// errors cite the whitepaper: each
// [*github.com/aasanchez/ocpp16types.ValidationError] has a Section such as
// "Security 5.1". These packages hold the 11 whitepaper
// messages:
//
//   - certificatesigned: CertificateSigned (sections 5.1 and 5.2)
//   - deletecertificate: DeleteCertificate (sections 5.3 and 5.4)
//   - extendedtriggermessage: ExtendedTriggerMessage (sections 5.5 and 5.6)
//   - getinstalledcertificateids: GetInstalledCertificateIds (sections 5.7
//     and 5.8)
//   - getlog: GetLog (sections 5.9 and 5.10)
//   - installcertificate: InstallCertificate (sections 5.11 and 5.12)
//   - logstatusnotification: LogStatusNotification (sections 5.13 and 5.14)
//   - securityeventnotification: SecurityEventNotification (sections 5.15 and
//     5.16), with a constant for each security event of section 8
//   - signcertificate: SignCertificate (sections 5.17 and 5.18)
//   - signedfirmwarestatusnotification: SignedFirmwareStatusNotification
//     (sections 5.19 and 5.20)
//   - signedupdatefirmware: SignedUpdateFirmware (sections 5.21 and 5.22)
//
// A field of type string[0..N] is a Go string. Its constructor checks that
// the field has at most N characters, and that it is printable ASCII: the
// whitepaper does not define string, so OCPP 1.6 section 2.2 applies. A
// field that holds PEM certificates also accepts the line breaks CR and LF
// (requirement A00.FR.507).
package ocpp16messages
