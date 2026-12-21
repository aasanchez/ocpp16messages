//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"testing"

	fsn "github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	got, err := fsn.NewReq(fsn.ReqFields{
		Status: types.FirmwareStatusInstalled,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.FirmwareStatusInstalled
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewReq_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := fsn.NewReq(fsn.ReqFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewReq_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := fsn.NewReq(fsn.ReqFields{
		Status: "Invalid",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
