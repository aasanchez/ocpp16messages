//go:build !functional && !integration

package cancelreservation_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/cancelreservation"
	types "github.com/evcorehq/ocpp16types"
)

const exampleReservationId = 42

// ExampleNewReq builds a CancelReservation.req message for a reservation.
func ExampleNewReq() {
	reservationId, err := types.NewInteger(exampleReservationId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req := cancelreservation.NewReq(cancelreservation.ReqFields{
		ReservationId: reservationId,
	})

	fmt.Println("reservationId:", req.ReservationId())
	// Output:
	// reservationId: 42
}
