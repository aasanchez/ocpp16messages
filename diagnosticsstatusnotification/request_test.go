//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"testing"

	dsn "github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	got, err := dsn.NewReq(dsn.ReqFields{
		Status: types.DiagnosticsStatusUploaded,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	want := types.DiagnosticsStatusUploaded
	if got.Status() != want {
		t.Errorf(testutil.ErrorMismatch, want, got.Status())
	}
}

func TestNewReq_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := dsn.NewReq(dsn.ReqFields{
		Status: "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewReq_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := dsn.NewReq(dsn.ReqFields{
		Status: "Invalid",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
