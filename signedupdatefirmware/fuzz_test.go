//go:build !functional && !integration

package signedupdatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzSignedUpdateFirmwareConf fuzzes status of SignedUpdateFirmware.conf: the
// constructor accepts exactly the values of UpdateFirmwareStatusEnumType.
func FuzzSignedUpdateFirmwareConf(f *testing.F) {
	f.Add(string(types.UpdateFirmwareStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := signedupdatefirmware.NewConf(signedupdatefirmware.ConfFields{
			Status: types.UpdateFirmwareStatusEnumType(value),
		})

		valid := types.UpdateFirmwareStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
