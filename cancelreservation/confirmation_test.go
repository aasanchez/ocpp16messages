//go:build !functional && !integration

package cancelreservation_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: types.CancelReservationStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.CancelReservationStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: "Invalid",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
