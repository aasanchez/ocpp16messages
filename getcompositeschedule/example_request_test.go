//go:build !functional && !integration

package getcompositeschedule_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleConnectorId = 1
	exampleDuration    = 3600
)

// ExampleNewReq builds a GetCompositeSchedule.req message for one hour of
// connector 1, in W. chargingRateUnit is optional; nil leaves it out.
func ExampleNewReq() {
	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	duration, err := types.NewInteger(exampleDuration)
	if err != nil {
		fmt.Println(err)

		return
	}

	unit := types.ChargingRateUnitTypeW

	req, err := getcompositeschedule.NewReq(getcompositeschedule.ReqFields{
		ConnectorId:      connectorId,
		Duration:         duration,
		ChargingRateUnit: &unit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connectorId:", req.ConnectorId())
	fmt.Println("duration:", req.Duration())
	fmt.Println("chargingRateUnit:", *req.ChargingRateUnit())
	// Output:
	// connectorId: 1
	// duration: 3600
	// chargingRateUnit: W
}
