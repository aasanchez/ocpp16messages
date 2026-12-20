//go:build !functional && !integration

package metervalues_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/metervalues"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// firstIndex is the index of the first element of a list.
	firstIndex = 0
	// sampleId is the connectorId, id, listVersion, reservationId or
	// transactionId that the tests build.
	sampleId = 1
	// sampleMeterValue is the sampled value that the tests build.
	sampleMeterValue = "1"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

const raceTimestamp = "2025-01-02T15:00:00Z"

func TestRace_MeterValuesReq(t *testing.T) {
	t.Parallel()

	fields := metervalues.ReqFields{
		ConnectorId:   testutil.Integer(sampleId),
		TransactionId: nil,
		MeterValue: []types.MeterValue{
			testutil.SimpleMeterValue(raceTimestamp, sampleMeterValue),
		},
	}

	req, err := metervalues.NewReq(fields)
	if err != nil {
		t.Fatalf("metervalues.NewReq: %v", err)
	}

	changed := testutil.SimpleMeterValue(raceTimestamp, "2")

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			fields.MeterValue[firstIndex] = changed

			return nil
		}

		got := req.MeterValue()[firstIndex].SampledValue()[firstIndex].Value()
		if got != "1" {
			return fmt.Errorf("%w: meterValue = %q, want 1", errChanged, got)
		}

		return nil
	})
}

// TestRace_MeterValuesConf builds MeterValues.conf from many goroutines at
// once.
func TestRace_MeterValuesConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = metervalues.NewConf()

		return nil
	})
}
