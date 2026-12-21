//go:build !functional && !integration

package cancelreservation_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzCancelReservationConf fuzzes status of CancelReservation.conf: the
// constructor accepts exactly the values of CancelReservationStatus.
func FuzzCancelReservationConf(f *testing.F) {
	f.Add(string(types.CancelReservationStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := cancelreservation.NewConf(cancelreservation.ConfFields{
			Status: types.CancelReservationStatus(value),
		})

		valid := types.CancelReservationStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
