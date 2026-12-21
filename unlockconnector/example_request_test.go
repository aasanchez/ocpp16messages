//go:build !functional && !integration

package unlockconnector_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/unlockconnector"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleConnectorId        = 1
	exampleInvalidConnectorId = 0
)

// ExampleNewReq builds an UnlockConnector.req message for connector 1.
func ExampleNewReq() {
	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := unlockconnector.NewReq(unlockconnector.ReqFields{
		ConnectorId: connectorId,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", req.ConnectorId())
	// Output:
	// connectorId: 1
}

// ExampleNewReq_connectorIdZero shows that NewReq rejects connectorId 0:
// section 6.53 requires connectorId > 0.
func ExampleNewReq_connectorIdZero() {
	connectorId, err := types.NewInteger(exampleInvalidConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = unlockconnector.NewReq(unlockconnector.ReqFields{
		ConnectorId: connectorId,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Rule)
	}
	// Output:
	// connectorId integer connectorId > 0
}
