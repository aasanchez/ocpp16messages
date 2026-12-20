//go:build !functional && !integration

package changeavailability_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/changeavailability"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleNegative         = -1
	exampleWholeChargePoint = 0
)

// ExampleNewReq builds a ChangeAvailability.req message that makes the whole
// Charge Point inoperative: connectorId 0 designates the Charge Point and
// all its connectors (section 6.7).
func ExampleNewReq() {
	connectorId, err := types.NewInteger(exampleWholeChargePoint)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := changeavailability.NewReq(changeavailability.ReqFields{
		ConnectorId: connectorId,
		Type:        types.AvailabilityTypeInoperative,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", req.ConnectorId())
	fmt.Println("type:", req.Type())
	// Output:
	// connectorId: 0
	// type: Inoperative
}

// ExampleNewReq_errors shows that NewReq reports every rule that the fields
// break, each with the path of its field.
func ExampleNewReq_errors() {
	connectorId, err := types.NewInteger(exampleNegative)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = changeavailability.NewReq(changeavailability.ReqFields{
		ConnectorId: connectorId,
		Type:        unknown,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// connectorId 6.7
	// type 7.4
}
