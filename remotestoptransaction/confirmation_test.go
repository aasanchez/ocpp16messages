//go:build !functional && !integration

package remotestoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
		Status: types.RemoteStartStopStatusAccepted,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.RemoteStartStopStatusAccepted
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
		Status: "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
