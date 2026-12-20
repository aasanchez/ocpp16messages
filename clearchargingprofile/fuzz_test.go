//go:build !functional && !integration

package clearchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func FuzzClearChargingProfileReq(f *testing.F) {
	f.Add("TxProfile")
	f.Add("")
	f.Add("txprofile")

	f.Fuzz(func(t *testing.T, purpose string) {
		value := types.ChargingProfilePurposeType(purpose)

		_, err := clearchargingprofile.NewReq(clearchargingprofile.ReqFields{
			Id:                     nil,
			ConnectorId:            nil,
			ChargingProfilePurpose: &value,
			StackLevel:             nil,
		})

		testutil.WantEnumErr(t, err, purpose, value.IsValid())
	})
}

// FuzzClearChargingProfileConf fuzzes status of ClearChargingProfile.conf: the
// constructor accepts exactly the values of ClearChargingProfileStatus.
func FuzzClearChargingProfileConf(f *testing.F) {
	f.Add(string(types.ClearChargingProfileStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
			Status: types.ClearChargingProfileStatus(value),
		})

		valid := types.ClearChargingProfileStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
