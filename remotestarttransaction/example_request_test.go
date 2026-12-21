//go:build !functional && !integration

package remotestarttransaction_test

import (
	"fmt"

	rst "github.com/evcorehq/ocpp16messages/remotestarttransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleConnectorId        = 1
	exampleInvalidConnectorId = 0
)

// ExampleNewReq builds a RemoteStartTransaction.req message that starts a
// transaction on connector 1. connectorId and chargingProfile are optional;
// nil leaves them out.
func ExampleNewReq() {
	idTag, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := rst.NewReq(rst.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           types.NewIdToken(idTag),
		ChargingProfile: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", *req.ConnectorId())
	fmt.Println("idTag:", req.IdTag())
	fmt.Println("chargingProfile:", req.ChargingProfile())
	// Output:
	// connectorId: 1
	// idTag: RFID-ABC123
	// chargingProfile: <nil>
}

// ExampleNewReq_connectorIdZero shows that NewReq rejects connectorId 0:
// section 6.33 says "connectorId SHALL be > 0".
func ExampleNewReq_connectorIdZero() {
	idTag, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId, err := types.NewInteger(exampleInvalidConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = rst.NewReq(rst.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           types.NewIdToken(idTag),
		ChargingProfile: nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Rule)
	}
	// Output:
	// connectorId connectorId SHALL be > 0
}
