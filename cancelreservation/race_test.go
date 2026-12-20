//go:build !functional && !integration

package cancelreservation_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// raceId is the id that the test builds.
	raceId = 1
)

// TestRace_CancelReservation builds CancelReservation.req and
// CancelReservation.conf from many goroutines at once.
func TestRace_CancelReservation(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = cancelreservation.NewReq(cancelreservation.ReqFields{
			ReservationId: testutil.Integer(raceId),
		})

		_, err := cancelreservation.NewConf(cancelreservation.ConfFields{
			Status: types.CancelReservationStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("cancelreservation.NewConf: %w", err)
		}

		return nil
	})
}
