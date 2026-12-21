//go:build !functional && !integration

package changeconfiguration_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzChangeConfigurationConf fuzzes status of ChangeConfiguration.conf: the
// constructor accepts exactly the values of ConfigurationStatus.
func FuzzChangeConfigurationConf(f *testing.F) {
	f.Add(string(types.ConfigurationStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
			Status: types.ConfigurationStatus(value),
		})

		valid := types.ConfigurationStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
