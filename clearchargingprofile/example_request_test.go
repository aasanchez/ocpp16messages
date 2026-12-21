//go:build !functional && !integration

package clearchargingprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a ClearChargingProfile.req message that clears every
// TxDefaultProfile. Every field is optional; nil leaves it out.
func ExampleNewReq() {
	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	req, err := clearchargingprofile.NewReq(clearchargingprofile.ReqFields{
		Id:                     nil,
		ConnectorId:            nil,
		ChargingProfilePurpose: &purpose,
		StackLevel:             nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("chargingProfilePurpose:", *req.ChargingProfilePurpose())
	fmt.Println("id:", req.Id())
	// Output:
	// chargingProfilePurpose: TxDefaultProfile
	// id: <nil>
}

// ExampleNewReq_invalidPurpose shows the error for a chargingProfilePurpose
// that is not a value of ChargingProfilePurposeType.
func ExampleNewReq_invalidPurpose() {
	purpose := types.ChargingProfilePurposeType("TxDefault")

	_, err := clearchargingprofile.NewReq(clearchargingprofile.ReqFields{
		Id:                     nil,
		ConnectorId:            nil,
		ChargingProfilePurpose: &purpose,
		StackLevel:             nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// chargingProfilePurpose 7.10
}
