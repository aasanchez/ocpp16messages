//go:build !functional && !integration

package heartbeat_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const (
	// raceTimestamp is the timestamp that the test builds.
	raceTimestamp = "2025-01-02T15:00:00Z"
)

// TestRace_Heartbeat builds Heartbeat.req and Heartbeat.conf from many
// goroutines at once.
func TestRace_Heartbeat(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = heartbeat.NewReq()
		_ = heartbeat.NewConf(heartbeat.ConfFields{
			CurrentTime: testutil.DateTime(raceTimestamp),
		})

		return nil
	})
}
