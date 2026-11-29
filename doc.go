// Package ocpp16messages provides Open Charge Point Protocol (OCPP) 1.6 message
// constructors and validation for Charge Points (EVSE) and Central Systems
// (CSMS/backends). It offers typed Req()/Conf() builders for all 28 OCPP 1.6
// operations of chapter 6 (Messages).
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
// Example:
//
//	package main
//
//	import (
//		"fmt"
//
//		"github.com/aasanchez/ocpp16messages/authorize"
//	)
//
//	func main() {
//		req, err := authorize.Req(authorize.ReqInput{
//			IdTag: "RFID-ABC123",
//		})
//		if err != nil {
//			fmt.Println(err)
//
//			return
//		}
//		fmt.Println(req.IdTag.String())
//	}
package ocpp16messages
