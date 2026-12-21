//go:build !functional && !integration

package bootnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a BootNotification.req message with the two required
// fields and one optional field.
func ExampleNewReq() {
	vendor, err := types.NewCiString20Type("VendorX")
	if err != nil {
		fmt.Println(err)

		return
	}

	model, err := types.NewCiString20Type("ModelY")
	if err != nil {
		fmt.Println(err)

		return
	}

	firmware, err := types.NewCiString50Type("1.2.3")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := bootnotification.NewReq(bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        model,
		ChargePointSerialNumber: nil,
		ChargePointVendor:       vendor,
		FirmwareVersion:         &firmware,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	})

	fmt.Println("chargePointVendor:", req.ChargePointVendor())
	fmt.Println("chargePointModel:", req.ChargePointModel())
	fmt.Println("firmwareVersion:", req.FirmwareVersion())
	fmt.Println("iccid:", req.Iccid())
	// Output:
	// chargePointVendor: VendorX
	// chargePointModel: ModelY
	// firmwareVersion: 1.2.3
	// iccid: <nil>
}
