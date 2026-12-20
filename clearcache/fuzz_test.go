//go:build !functional && !integration

package clearcache_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzClearCacheConf fuzzes status of ClearCache.conf: the
// constructor accepts exactly the values of ClearCacheStatus.
func FuzzClearCacheConf(f *testing.F) {
	f.Add(string(types.ClearCacheStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := clearcache.NewConf(clearcache.ConfFields{
			Status: types.ClearCacheStatus(value),
		})

		valid := types.ClearCacheStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
