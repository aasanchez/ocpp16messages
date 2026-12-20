//go:build !functional && !integration

package reservenow_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reservenow"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// sampleIdTag is the idTag that the tests build.
	sampleIdTag = "TAG-1"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

const testTimestamp = "2025-01-02T15:00:00Z"

func TestRace_ReserveNowReq(t *testing.T) {
	t.Parallel()

	parentIdTag := testutil.IdToken("PARENT-1")
	fields := reservenow.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		ExpiryDate:    testutil.DateTime(testTimestamp),
		IdTag:         testutil.IdToken(sampleIdTag),
		ParentIdTag:   &parentIdTag,
		ReservationId: testutil.Integer(sampleId),
	}

	req, err := reservenow.NewReq(fields)
	if err != nil {
		t.Fatalf("reservenow.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ParentIdTag = testutil.IdToken(strconv.Itoa(iteration))

			return nil
		}

		if got := req.ParentIdTag().String(); got != "PARENT-1" {
			return fmt.Errorf(
				"%w: ParentIdTag() = %q, want PARENT-1",
				errChanged, got,
			)
		}

		return nil
	})
}

// TestRace_ReserveNowConf builds ReserveNow.conf from many goroutines at once.
func TestRace_ReserveNowConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := reservenow.NewConf(reservenow.ConfFields{
			Status: types.ReservationStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("reservenow.NewConf: %w", err)
		}

		return nil
	})
}
