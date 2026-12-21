//go:build !functional && !integration

package changeavailability_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// raceZero is a connectorId of the whole Charge Point or a
	// listVersion.
	raceZero = 0
)

// TestRace_ChangeAvailabilityReq builds ChangeAvailability.req from many
// goroutines at once.
func TestRace_ChangeAvailabilityReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := changeavailability.NewReq(changeavailability.ReqFields{
			ConnectorId: testutil.Integer(raceZero),
			Type:        types.AvailabilityTypeOperative,
		})
		if err != nil {
			return fmt.Errorf("changeavailability.NewReq: %w", err)
		}

		return nil
	})
}
