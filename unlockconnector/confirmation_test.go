//go:build !functional && !integration

package unlockconnector_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := unlockconnector.NewConf(unlockconnector.ConfFields{
		Status: types.UnlockStatusUnlocked,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.UnlockStatusUnlocked
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.NewConf(unlockconnector.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.NewConf(unlockconnector.ConfFields{
		Status: "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
