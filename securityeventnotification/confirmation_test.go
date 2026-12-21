//go:build !functional && !integration

package securityeventnotification_test

import (
	"testing"

	sen "github.com/evcorehq/ocpp16messages/securityeventnotification"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := sen.NewConf(); got != (sen.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
