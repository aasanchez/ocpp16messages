//go:build !functional && !integration

package cancelreservation_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// The spec gives reservationId the type integer with no other rule, so a
// negative reservationId is valid (section 6.5).
const negative = -1

func TestNewReq(t *testing.T) {
	t.Parallel()

	req := cancelreservation.NewReq(cancelreservation.ReqFields{
		ReservationId: testutil.Integer(negative),
	})

	if got := req.ReservationId().Value(); got != negative {
		t.Errorf(testutil.ErrorMismatchValue, negative, got)
	}
}
