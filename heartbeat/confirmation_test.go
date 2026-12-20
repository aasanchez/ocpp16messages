//go:build !functional && !integration

package heartbeat_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const testCurrentTime = "2025-01-02T15:00:00Z"

func TestNewConf(t *testing.T) {
	t.Parallel()

	conf := heartbeat.NewConf(heartbeat.ConfFields{
		CurrentTime: testutil.DateTime(testCurrentTime),
	})

	if got := conf.CurrentTime().String(); got != testCurrentTime {
		t.Errorf(testutil.ErrorMismatch, testCurrentTime, got)
	}
}
