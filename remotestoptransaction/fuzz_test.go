//go:build !functional && !integration

package remotestoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzRemoteStopTransactionConf fuzzes status of RemoteStopTransaction.conf:
// the constructor accepts exactly the values of RemoteStartStopStatus.
func FuzzRemoteStopTransactionConf(f *testing.F) {
	f.Add(string(types.RemoteStartStopStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := remotestoptransaction.NewConf(
			remotestoptransaction.ConfFields{
				Status: types.RemoteStartStopStatus(value),
			},
		)

		valid := types.RemoteStartStopStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
