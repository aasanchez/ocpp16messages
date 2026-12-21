//go:build !functional && !integration

package reset_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reset"
	types "github.com/evcorehq/ocpp16types"
)

func FuzzResetReq(f *testing.F) {
	f.Add("Hard")
	f.Add("")
	f.Add("hard")

	f.Fuzz(func(t *testing.T, resetType string) {
		_, err := reset.NewReq(reset.ReqFields{
			Type: types.ResetType(resetType),
		})

		testutil.WantEnumErr(
			t, err, resetType, types.ResetType(resetType).IsValid(),
		)
	})
}

// FuzzResetConf fuzzes status of Reset.conf: the
// constructor accepts exactly the values of ResetStatus.
func FuzzResetConf(f *testing.F) {
	f.Add(string(types.ResetStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := reset.NewConf(reset.ConfFields{
			Status: types.ResetStatus(value),
		})

		valid := types.ResetStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
