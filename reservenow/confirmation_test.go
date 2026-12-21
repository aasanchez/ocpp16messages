//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reservenow"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := reservenow.NewConf(reservenow.ConfFields{
		Status: types.ReservationStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.ReservationStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := reservenow.NewConf(reservenow.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := reservenow.NewConf(reservenow.ConfFields{
		Status: "Invalid",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
