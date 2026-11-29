package changeavailability_test

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/changeavailability"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := changeavailability.NewConf(changeavailability.ConfFields{
		Status: types.AvailabilityStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.AvailabilityStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := changeavailability.NewConf(changeavailability.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := changeavailability.NewConf(changeavailability.ConfFields{
		Status: "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
