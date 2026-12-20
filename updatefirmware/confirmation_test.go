//go:build !functional && !integration

package updatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := updatefirmware.NewConf(); got != (updatefirmware.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
