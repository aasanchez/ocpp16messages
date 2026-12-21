//go:build !functional && !integration

package signedfirmwarestatusnotification_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// TestRace_SignedFirmwareStatusNotification builds
// SignedFirmwareStatusNotification.req and .conf from many goroutines at once.
func TestRace_SignedFirmwareStatusNotification(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = signedfirmwarestatusnotification.NewConf()

		_, err := signedfirmwarestatusnotification.NewReq(
			signedfirmwarestatusnotification.ReqFields{
				Status:    types.FirmwareStatusEnumTypeDownloaded,
				RequestId: nil,
			},
		)
		if err != nil {
			return fmt.Errorf(
				"signedfirmwarestatusnotification.NewReq: %w", err,
			)
		}

		return nil
	})
}
