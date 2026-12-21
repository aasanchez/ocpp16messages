//go:build !functional && !integration

package unlockconnector_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
)

// TestRace_UnlockConnectorReq builds UnlockConnector.req from many goroutines
// at once.
func TestRace_UnlockConnectorReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := unlockconnector.NewReq(unlockconnector.ReqFields{
			ConnectorId: testutil.Integer(testConnectorId),
		})
		if err != nil {
			return fmt.Errorf("unlockconnector.NewReq: %w", err)
		}

		return nil
	})
}
