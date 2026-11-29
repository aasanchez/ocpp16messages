package reset_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	"github.com/aasanchez/ocpp16messages/v2/reset"
	types "github.com/aasanchez/ocpp16types"
)

const (
	errStatus = "status"
)

func TestConf_Valid_Accepted(t *testing.T) {
	t.Parallel()

	conf, err := reset.Conf(reset.ConfInput{Status: "Accepted"})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.ResetStatusAccepted {
		t.Errorf(
			testutil.ErrorMismatch,
			types.ResetStatusAccepted,
			conf.Status,
		)
	}
}

func TestConf_Valid_Rejected(t *testing.T) {
	t.Parallel()

	conf, err := reset.Conf(reset.ConfInput{Status: "Rejected"})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.ResetStatusRejected {
		t.Errorf(
			testutil.ErrorMismatch,
			types.ResetStatusRejected,
			conf.Status,
		)
	}
}

func TestConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := reset.Conf(reset.ConfInput{Status: ""})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Unknown(t *testing.T) {
	t.Parallel()

	_, err := reset.Conf(reset.ConfInput{Status: "Unknown"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "unknown status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Lowercase(t *testing.T) {
	t.Parallel()

	_, err := reset.Conf(reset.ConfInput{Status: "accepted"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "lowercase status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Pending(t *testing.T) {
	t.Parallel()

	_, err := reset.Conf(reset.ConfInput{Status: "Pending"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "Pending (invalid for Reset)")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}
