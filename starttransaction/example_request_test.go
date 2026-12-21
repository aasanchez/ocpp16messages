//go:build !functional && !integration

package starttransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a StartTransaction.req message for connector 1.
func ExampleNewReq() {
	idTag, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	timestamp, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	const (
		connector = 1
		meterWh   = 1000
	)

	connectorId, err := types.NewInteger(connector)
	if err != nil {
		fmt.Println(err)

		return
	}

	meterStart, err := types.NewInteger(meterWh)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := starttransaction.NewReq(starttransaction.ReqFields{
		ConnectorId:   connectorId,
		IdTag:         types.NewIdToken(idTag),
		MeterStart:    meterStart,
		ReservationId: nil,
		Timestamp:     timestamp,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", req.ConnectorId())
	fmt.Println("idTag:", req.IdTag())
	fmt.Println("meterStart:", req.MeterStart())
	// Output:
	// connectorId: 1
	// idTag: RFID-ABC123
	// meterStart: 1000
}

// ExampleNewReq_connectorIdZero shows the error for connectorId 0. Section
// 6.45 gives connectorId the rule "integer connectorId > 0". The zero value
// of [types.Integer] is 0.
func ExampleNewReq_connectorIdZero() {
	_, err := starttransaction.NewReq(starttransaction.ReqFields{
		ConnectorId:   types.Integer{},
		IdTag:         types.IdToken{},
		MeterStart:    types.Integer{},
		ReservationId: nil,
		Timestamp:     types.DateTime{},
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// connectorId 6.45
}
