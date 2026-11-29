// Package ocpp16messages provides Open Charge Point Protocol (OCPP) 1.6 message
// constructors and validation for Charge Points (EVSE) and Central Systems
// (CSMS/backends). It offers typed constructors for the messages of all 28
// OCPP 1.6 operations of chapter 6 (Messages).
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
// The packages of the Core profile use this API: authorize,
// bootnotification, changeavailability, changeconfiguration, clearcache,
// datatransfer, getconfiguration, heartbeat, metervalues,
// remotestarttransaction, remotestoptransaction, reset, starttransaction,
// statusnotification, stoptransaction and unlockconnector. The other
// packages still use the Req and Conf functions with ReqInput and ConfInput
// structs; they move to NewReq and NewConf before v1.1.0.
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
package ocpp16messages
