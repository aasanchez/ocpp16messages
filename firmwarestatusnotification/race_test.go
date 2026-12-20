//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// TestRace_FirmwareStatusNotification builds FirmwareStatusNotification.req and
// .conf from many goroutines at once.
func TestRace_FirmwareStatusNotification(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = firmwarestatusnotification.NewConf()

		_, err := firmwarestatusnotification.NewReq(
			firmwarestatusnotification.ReqFields{
				Status: types.FirmwareStatusDownloaded,
			},
		)
		if err != nil {
			return fmt.Errorf("firmwarestatusnotification.NewReq: %w", err)
		}

		return nil
	})
}
