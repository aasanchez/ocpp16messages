//go:build !functional && !integration

package triggermessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleConnectorId        = 1
	exampleInvalidConnectorId = 0
)

// ExampleNewReq builds a TriggerMessage.req message that asks for the
// StatusNotification of connector 1.
func ExampleNewReq() {
	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := triggermessage.NewReq(triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerStatusNotification,
		ConnectorId:      &connectorId,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestedMessage:", req.RequestedMessage())
	fmt.Println("connectorId:", *req.ConnectorId())
	// Output:
	// requestedMessage: StatusNotification
	// connectorId: 1
}

// ExampleNewReq_connectorIdZero shows that NewReq rejects connectorId 0:
// section 6.51 requires connectorId > 0. Leave connectorId nil when the
// request does not apply to a specific connector.
func ExampleNewReq_connectorIdZero() {
	connectorId, err := types.NewInteger(exampleInvalidConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = triggermessage.NewReq(triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerStatusNotification,
		ConnectorId:      &connectorId,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Rule)
	}
	// Output:
	// connectorId integer connectorId > 0
}
