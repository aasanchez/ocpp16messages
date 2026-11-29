package metervalues_test

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/metervalues"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := metervalues.NewConf(); got != (metervalues.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
