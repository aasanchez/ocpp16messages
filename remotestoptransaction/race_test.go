//go:build !functional && !integration

package remotestoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
)

const (
	// raceId is the id that the test builds.
	raceId = 1
)

// TestRace_RemoteStopTransactionReq builds RemoteStopTransaction.req from many
// goroutines at once.
func TestRace_RemoteStopTransactionReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = remotestoptransaction.NewReq(remotestoptransaction.ReqFields{
			TransactionId: testutil.Integer(raceId),
		})

		return nil
	})
}
