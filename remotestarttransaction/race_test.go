//go:build !functional && !integration

package remotestarttransaction_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	rst "github.com/evcorehq/ocpp16messages/remotestarttransaction"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// sampleId is the connectorId, id, listVersion, reservationId or
	// transactionId that the tests build.
	sampleId = 1
	// sampleIdTag is the idTag that the tests build.
	sampleIdTag = "TAG-1"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_RemoteStartTransactionReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(sampleId)
	fields := rst.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           testutil.IdToken(sampleIdTag),
		ChargingProfile: nil,
	}

	req, err := rst.NewReq(fields)
	if err != nil {
		t.Fatalf("remotestarttransaction.NewReq: %v", err)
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
