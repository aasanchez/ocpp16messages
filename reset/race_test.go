//go:build !functional && !integration

package reset_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reset"
	types "github.com/evcorehq/ocpp16types"
)

// TestRace_Reset builds Reset.req and Reset.conf from many goroutines at once.
func TestRace_Reset(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := reset.NewReq(reset.ReqFields{Type: types.ResetTypeSoft})
		if err != nil {
			return fmt.Errorf("reset.NewReq: %w", err)
		}

		_, err = reset.NewConf(reset.ConfFields{
			Status: types.ResetStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("reset.NewConf: %w", err)
		}

		return nil
	})
}
