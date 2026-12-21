//go:build !functional && !integration

package triggermessage_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_TriggerMessageReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(sampleId)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerHeartbeat,
		ConnectorId:      &connectorId,
	}

	req, err := triggermessage.NewReq(fields)
	if err != nil {
		t.Fatalf("triggermessage.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ConnectorId = testutil.Integer(iteration)

			return nil
		}

		if got := req.ConnectorId().Value(); got != sampleId {
			return fmt.Errorf("%w: ConnectorId() = %d, want 1", errChanged, got)
		}

		return nil
	})
}

// TestRace_TriggerMessageConf builds TriggerMessage.conf from many goroutines
// at once.
func TestRace_TriggerMessageConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := triggermessage.NewConf(triggermessage.ConfFields{
			Status: types.TriggerMessageStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("triggermessage.NewConf: %w", err)
		}

		return nil
	})
}
