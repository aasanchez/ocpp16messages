//go:build !functional && !integration

package reservenow_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/reservenow"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleAnyConnector  = 0
	exampleReservationId = 42
)

// ExampleNewReq builds a ReserveNow.req message for any connector:
// connectorId 0 means that the reservation is not for a specific connector
// (section 6.37). parentIdTag is optional; nil leaves it out.
func ExampleNewReq() {
	connectorId, err := types.NewInteger(exampleAnyConnector)
	if err != nil {
		fmt.Println(err)

		return
	}

	expiryDate, err := types.NewDateTime("2025-01-02T16:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	idTag, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	reservationId, err := types.NewInteger(exampleReservationId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := reservenow.NewReq(reservenow.ReqFields{
		ConnectorId:   connectorId,
		ExpiryDate:    expiryDate,
		IdTag:         types.NewIdToken(idTag),
		ParentIdTag:   nil,
		ReservationId: reservationId,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", req.ConnectorId())
	fmt.Println("idTag:", req.IdTag())
	fmt.Println("expiryDate:", req.ExpiryDate())
	// Output:
	// connectorId: 0
	// idTag: RFID-ABC123
	// expiryDate: 2025-01-02T16:00:00Z
}
