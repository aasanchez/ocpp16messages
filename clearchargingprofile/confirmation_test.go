//go:build !functional && !integration

package clearchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: types.ClearChargingProfileStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.ClearChargingProfileStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: "Invalid",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
