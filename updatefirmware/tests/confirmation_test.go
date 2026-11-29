package updatefirmware_test

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	"github.com/aasanchez/ocpp16messages/v2/updatefirmware"
)

func TestConf_Success(t *testing.T) {
	t.Parallel()

	input := updatefirmware.ConfInput{}

	_, err := updatefirmware.Conf(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestConf_ReturnsEmptyMessage(t *testing.T) {
	t.Parallel()

	input := updatefirmware.ConfInput{}

	conf, err := updatefirmware.Conf(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	expected := updatefirmware.ConfMessage{}
	if conf != expected {
		t.Errorf(testutil.ErrorMismatchValue, expected, conf)
	}
}
