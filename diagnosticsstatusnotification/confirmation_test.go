//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"testing"

	dsn "github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := dsn.NewConf(); got != (dsn.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
