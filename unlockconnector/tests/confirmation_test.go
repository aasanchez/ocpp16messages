package unlockconnector_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	"github.com/aasanchez/ocpp16messages/v2/unlockconnector"
	types "github.com/aasanchez/ocpp16types"
)

const (
	errStatus = "status"
)

func TestConf_Valid_Unlocked(t *testing.T) {
	t.Parallel()

	conf, err := unlockconnector.Conf(unlockconnector.ConfInput{
		Status: "Unlocked",
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.UnlockStatusUnlocked {
		t.Errorf(
			testutil.ErrorMismatch,
			types.UnlockStatusUnlocked,
			conf.Status,
		)
	}
}

func TestConf_Valid_UnlockFailed(t *testing.T) {
	t.Parallel()

	conf, err := unlockconnector.Conf(unlockconnector.ConfInput{
		Status: "UnlockFailed",
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.UnlockStatusUnlockFailed {
		t.Errorf(
			testutil.ErrorMismatch,
			types.UnlockStatusUnlockFailed,
			conf.Status,
		)
	}
}

func TestConf_Valid_NotSupported(t *testing.T) {
	t.Parallel()

	conf, err := unlockconnector.Conf(unlockconnector.ConfInput{
		Status: "NotSupported",
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status != types.UnlockStatusNotSupported {
		t.Errorf(
			testutil.ErrorMismatch,
			types.UnlockStatusNotSupported,
			conf.Status,
		)
	}
}

func TestConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.Conf(unlockconnector.ConfInput{Status: ""})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Unknown(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.Conf(unlockconnector.ConfInput{Status: "Unknown"})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "unknown status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Lowercase(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.Conf(unlockconnector.ConfInput{
		Status: "unlocked",
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "lowercase status")
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}

func TestConf_InvalidStatus_Accepted(t *testing.T) {
	t.Parallel()

	_, err := unlockconnector.Conf(unlockconnector.ConfInput{
		Status: "Accepted",
	})
	if err == nil {
		t.Errorf(
			testutil.ErrorWantNil,
			"Accepted (invalid for UnlockConnector)",
		)
	}

	if !strings.Contains(err.Error(), errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}
}
