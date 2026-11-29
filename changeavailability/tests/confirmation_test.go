package changeavailability_test

import (
	"strings"
	"testing"

	ca "github.com/aasanchez/ocpp16messages/v2/changeavailability"
	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

const (
	errStatus = "status"
)

func TestConf_Valid_Accepted(t *testing.T) {
	t.Parallel()

	conf, err := ca.Conf(ca.ConfInput{Status: "Accepted"})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.AvailabilityStatusAccepted {
		t.Errorf(
			testutil.ErrorMismatch,
			types.AvailabilityStatusAccepted,
			conf.Status,
		)
	}
}

func TestConf_Valid_Rejected(t *testing.T) {
	t.Parallel()

	conf, err := ca.Conf(ca.ConfInput{Status: "Rejected"})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.AvailabilityStatusRejected {
		t.Errorf(
			testutil.ErrorMismatch,
			types.AvailabilityStatusRejected,
			conf.Status,
		)
	}
}

func TestConf_Valid_Scheduled(t *testing.T) {
	t.Parallel()

	conf, err := ca.Conf(ca.ConfInput{Status: "Scheduled"})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.AvailabilityStatusScheduled {
		t.Errorf(
			testutil.ErrorMismatch,
			types.AvailabilityStatusScheduled,
			conf.Status,
		)
	}
}

func TestConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := ca.Conf(ca.ConfInput{Status: ""})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Unknown(t *testing.T) {
	t.Parallel()

	_, err := ca.Conf(ca.ConfInput{Status: "Unknown"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "unknown status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Lowercase(t *testing.T) {
	t.Parallel()

	_, err := ca.Conf(ca.ConfInput{Status: "accepted"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "lowercase status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Pending(t *testing.T) {
	t.Parallel()

	_, err := ca.Conf(ca.ConfInput{Status: "Pending"})
	if err == nil {
		t.Errorf(
			testutil.ErrorWantNil,
			"Pending (invalid for ChangeAvailability)",
		)
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}
