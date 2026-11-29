package metervalues_test

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	"github.com/aasanchez/ocpp16messages/v2/metervalues"
)

func TestConf_Success(t *testing.T) {
	t.Parallel()

	input := metervalues.ConfInput{}

	_, err := metervalues.Conf(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestConf_ReturnsEmptyMessage(t *testing.T) {
	t.Parallel()

	input := metervalues.ConfInput{}

	conf, err := metervalues.Conf(input)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	expected := metervalues.ConfMessage{}
	if conf != expected {
		t.Errorf(testutil.ErrorMismatchValue, expected, conf)
	}
}
