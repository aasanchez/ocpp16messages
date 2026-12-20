//go:build !functional && !integration

package extendedtriggermessage_test

import (
	"errors"
	"fmt"
	"testing"

	etm "github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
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

func TestRace_ExtendedTriggerMessageReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(sampleId)
	fields := etm.ReqFields{
		RequestedMessage: types.MessageTriggerEnumTypeHeartbeat,
		ConnectorId:      &connectorId,
	}

	req, err := etm.NewReq(fields)
	if err != nil {
		t.Fatalf("extendedtriggermessage.NewReq: %v", err)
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
