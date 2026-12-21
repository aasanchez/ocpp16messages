//go:build !functional && !integration

package getlocallistversion_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// listVersion -1 means that the Charge Point has no list, and 0 that the
// list is empty (errata v4.0, item 3.52), so both are valid here.
const noList = -1

func TestNewConf(t *testing.T) {
	t.Parallel()

	conf := getlocallistversion.NewConf(getlocallistversion.ConfFields{
		ListVersion: testutil.Integer(noList),
	})

	if got := conf.ListVersion().Value(); got != noList {
		t.Errorf(testutil.ErrorMismatchValue, noList, got)
	}
}
