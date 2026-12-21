//go:build !functional && !integration

package statusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// exampleNegativeConnectorId breaks the rule "integer connectorId >= 0"
// (section 6.47).
const exampleNegativeConnectorId = -1

// ExampleNewReq builds a StatusNotification.req message that reports
// connector 1 as available.
func ExampleNewReq() {
	const connector = 1

	connectorId, err := types.NewInteger(connector)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     connectorId,
		ErrorCode:       types.ChargePointErrorCodeNoError,
		Info:            nil,
		Status:          types.ChargePointStatusAvailable,
		Timestamp:       nil,
		VendorId:        nil,
		VendorErrorCode: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", req.ConnectorId())
	fmt.Println("errorCode:", req.ErrorCode())
	fmt.Println("status:", req.Status())
	// Output:
	// connectorId: 1
	// errorCode: NoError
	// status: Available
}

// ExampleNewReq_errors shows that NewReq reports every failure at once. Each
// error is a [*types.ValidationError] with the path of its field.
func ExampleNewReq_errors() {
	connectorId, err := types.NewInteger(exampleNegativeConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     connectorId,
		ErrorCode:       "",
		Info:            nil,
		Status:          "Broken",
		Timestamp:       nil,
		VendorId:        nil,
		VendorErrorCode: nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field+":", validationErr.Rule)
	}
	// Output:
	// connectorId: integer connectorId >= 0
	// errorCode: Required
	// status: not a value of the ChargePointStatus enumeration
}
