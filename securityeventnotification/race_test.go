//go:build !functional && !integration

package securityeventnotification_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	sen "github.com/evcorehq/ocpp16messages/securityeventnotification"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

const raceTimestamp = "2025-01-02T15:00:00Z"

// sampleTechInfo is the techInfo of SecurityEventNotification.req.
const sampleTechInfo = "firmware 1.2.0"

func TestRace_SecurityEventNotificationReq(t *testing.T) {
	t.Parallel()

	techInfo := sampleTechInfo
	fields := sen.ReqFields{
		Type:      sen.EventFirmwareUpdated,
		Timestamp: testutil.DateTime(raceTimestamp),
		TechInfo:  &techInfo,
	}

	req, err := sen.NewReq(fields)
	if err != nil {
		t.Fatalf("securityeventnotification.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.TechInfo = strconv.Itoa(iteration)

			return nil
		}

		if got := *req.TechInfo(); got != sampleTechInfo {
			return fmt.Errorf(
				"%w: TechInfo() = %q, want %q",
				errChanged, got, sampleTechInfo,
			)
		}

		return nil
	})
}

// TestRace_SecurityEventNotificationConf builds SecurityEventNotification.conf
// from many goroutines at once.
func TestRace_SecurityEventNotificationConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = sen.NewConf()

		return nil
	})
}
