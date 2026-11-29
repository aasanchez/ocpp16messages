package reset_test

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/reset"
	types "github.com/aasanchez/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := reset.NewConf(reset.ConfFields{
		Status: types.ResetStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.ResetStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := reset.NewConf(reset.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := reset.NewConf(reset.ConfFields{
		Status: "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
