//go:build !functional && !integration

package getlocallistversion_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const (
	// raceZero is a connectorId of the whole Charge Point or a
	// listVersion.
	raceZero = 0
)

// TestRace_GetLocalListVersion builds GetLocalListVersion.req and
// GetLocalListVersion.conf from many goroutines at once.
func TestRace_GetLocalListVersion(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = getlocallistversion.NewReq()
		_ = getlocallistversion.NewConf(getlocallistversion.ConfFields{
			ListVersion: testutil.Integer(raceZero),
		})

		return nil
	})
}
