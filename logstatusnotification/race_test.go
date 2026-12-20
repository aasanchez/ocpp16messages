//go:build !functional && !integration

package logstatusnotification_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// TestRace_LogStatusNotification builds LogStatusNotification.req and .conf
// from many goroutines at once.
func TestRace_LogStatusNotification(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = logstatusnotification.NewConf()

		_, err := logstatusnotification.NewReq(logstatusnotification.ReqFields{
			Status:    types.UploadLogStatusEnumTypeUploaded,
			RequestId: nil,
		})
		if err != nil {
			return fmt.Errorf("logstatusnotification.NewReq: %w", err)
		}

		return nil
	})
}
