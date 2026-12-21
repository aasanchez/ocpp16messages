//go:build !functional && !integration

package changeconfiguration_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
		Status: types.ConfigurationStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.ConfigurationStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
		Status: "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
