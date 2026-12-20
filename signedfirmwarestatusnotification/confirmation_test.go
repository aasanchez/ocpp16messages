//go:build !functional && !integration

package signedfirmwarestatusnotification_test

import (
	"testing"

	sfsn "github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := sfsn.NewConf(); got != (sfsn.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
