//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"testing"

	fsn "github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := fsn.NewConf(); got != (fsn.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
