//go:build !functional && !integration

package stoptransaction_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// firstIndex is the index of the first element of a list.
	firstIndex = 0
	// sampleMeterValue is the sampled value that the tests build.
	sampleMeterValue = "1"
	// acceptedStatus is the Accepted value of the status enumerations.
	acceptedStatus = "Accepted"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

const raceTimestamp = "2025-01-02T15:00:00Z"

func TestRace_StopTransactionReq(t *testing.T) {
	t.Parallel()

	reason := types.ReasonLocal
	fields := stoptransaction.ReqFields{
		IdTag:         nil,
		MeterStop:     testutil.Integer(sampleId),
		Timestamp:     testutil.DateTime(raceTimestamp),
		TransactionId: testutil.Integer(sampleId),
		Reason:        &reason,
		TransactionData: []types.MeterValue{
			testutil.SimpleMeterValue(raceTimestamp, sampleMeterValue),
		},
	}

	req, err := stoptransaction.NewReq(fields)
	if err != nil {
		t.Fatalf("stoptransaction.NewReq: %v", err)
	}

	changed := testutil.SimpleMeterValue(raceTimestamp, "2")

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			fields.TransactionData[firstIndex] = changed
			*fields.Reason = types.ReasonOther

			return nil
		}

		if *req.Reason() != types.ReasonLocal {
			return fmt.Errorf(
				"%w: Reason() = %q, want Local",
				errChanged, *req.Reason(),
			)
		}

		_ = req.TransactionData()

		return nil
	})
}

func TestRace_StopTransactionConf(t *testing.T) {
	t.Parallel()

	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      acceptedStatus,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})
	fields := stoptransaction.ConfFields{IdTagInfo: &info}

	conf, err := stoptransaction.NewConf(fields)
	if err != nil {
		t.Fatalf("stoptransaction.NewConf: %v", err)
	}

	blocked := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      "Blocked",
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			*fields.IdTagInfo = blocked

			return nil
		}

		if conf.IdTagInfo().Status() != types.AuthorizationStatusAccepted {
			return fmt.Errorf(
				"%w: status = %q, want Accepted",
				errChanged,
				conf.IdTagInfo().Status(),
			)
		}

		return nil
	})
}
