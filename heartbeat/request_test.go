//go:build !functional && !integration

package heartbeat_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/heartbeat"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	if got := heartbeat.NewReq(); got != (heartbeat.Req{}) {
		t.Errorf("NewReq() = %+v, want the zero value", got)
	}
}
