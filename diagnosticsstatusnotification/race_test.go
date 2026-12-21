//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// TestRace_DiagnosticsStatusNotification builds
// DiagnosticsStatusNotification.req and .conf from many goroutines at once.
func TestRace_DiagnosticsStatusNotification(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = diagnosticsstatusnotification.NewConf()

		_, err := diagnosticsstatusnotification.NewReq(
			diagnosticsstatusnotification.ReqFields{
				Status: types.DiagnosticsStatusUploaded,
			},
		)
		if err != nil {
			return fmt.Errorf("diagnosticsstatusnotification.NewReq: %w", err)
		}

		return nil
	})
}
