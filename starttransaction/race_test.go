//go:build !functional && !integration

package starttransaction_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// sampleId is the connectorId, id, listVersion, reservationId or
	// transactionId that the tests build.
	sampleId = 1
	// sampleZero is a connectorId of the whole Charge Point, a meterStart,
	// a stackLevel, a startPeriod or a listVersion.
	sampleZero = 0
	// sampleIdTag is the idTag that the tests build.
	sampleIdTag = "TAG-1"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

const raceTimestamp = "2025-01-02T15:00:00Z"

func TestRace_StartTransactionReq(t *testing.T) {
	t.Parallel()

	reservationId := testutil.Integer(sampleId)
	fields := starttransaction.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		IdTag:         testutil.IdToken(sampleIdTag),
		MeterStart:    testutil.Integer(sampleZero),
		ReservationId: &reservationId,
		Timestamp:     testutil.DateTime(raceTimestamp),
	}

	req, err := starttransaction.NewReq(fields)
	if err != nil {
		t.Fatalf("starttransaction.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ReservationId = testutil.Integer(iteration)

			return nil
		}

		if req.ReservationId().Value() != sampleId {
			return fmt.Errorf(
				"%w: ReservationId() = %v, want 1",
				errChanged, req.ReservationId(),
			)
		}

		return nil
	})
}

const (
	// raceId is the id that the test builds.
	raceId = 1
)

// TestRace_StartTransactionConf builds StartTransaction.conf from many
// goroutines at once.
func TestRace_StartTransactionConf(t *testing.T) {
	t.Parallel()

	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      string(types.AuthorizationStatusAccepted),
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := starttransaction.NewConf(starttransaction.ConfFields{
			IdTagInfo:     info,
			TransactionId: testutil.Integer(raceId),
		})
		if err != nil {
			return fmt.Errorf("starttransaction.NewConf: %w", err)
		}

		return nil
	})
}
