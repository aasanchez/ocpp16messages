//go:build !functional && !integration

package statusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/statusnotification"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	if got := statusnotification.NewConf(); got != (statusnotification.Conf{}) {
		t.Errorf("NewConf() = %+v, want the zero value", got)
	}
}
