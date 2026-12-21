//go:build !functional && !integration

package setchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzSetChargingProfileConf fuzzes status of SetChargingProfile.conf: the
// constructor accepts exactly the values of ChargingProfileStatus.
func FuzzSetChargingProfileConf(f *testing.F) {
	f.Add(string(types.ChargingProfileStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := setchargingprofile.NewConf(setchargingprofile.ConfFields{
			Status: types.ChargingProfileStatus(value),
		})

		valid := types.ChargingProfileStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
