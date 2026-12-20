//go:build !functional && !integration

package remotestarttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	rst "github.com/evcorehq/ocpp16messages/remotestarttransaction"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	got, err := rst.NewConf(rst.ConfFields{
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

	_, err := rst.NewConf(rst.ConfFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := rst.NewConf(rst.ConfFields{
		Status: "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
