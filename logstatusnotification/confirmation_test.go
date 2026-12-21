//go:build !functional && !integration

package logstatusnotification_test

import (
	"testing"

	lsn "github.com/evcorehq/ocpp16messages/logstatusnotification"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := lsn.NewConf(); got != (lsn.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
