//go:build fuzz

package fuzz

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	mv "github.com/aasanchez/ocpp16messages/metervalues"
	types "github.com/aasanchez/ocpp16types"
)

func FuzzMeterValuesReq(f *testing.F) {
	f.Add(0, false, 0, false, "", "")
	f.Add(1, false, 0, true, "2025-01-15T10:30:00Z", "100")
	f.Add(-1, false, 0, true, "2025-01-15T10:30:00Z", "100")
	f.Add(1, true, -1, true, "2025-01-15T10:30:00Z", "100")
	f.Add(1, true, 1, true, "bad-timestamp", "100")
	f.Add(1, true, 1, true, "2025-01-15T10:30:00Z", "")

	f.Fuzz(func(
		t *testing.T,
		connectorId int,
		hasTransactionId bool,
		transactionId int,
		hasMeterValue bool,
		timestamp string,
		value string,
	) {
		if len(timestamp) > maxFuzzLen || len(value) > maxFuzzLen {
			t.Skip()
		}

		var transactionIdPtr *int
		if hasTransactionId {
			transactionIdPtr = &transactionId
		}

		var metervalues []testutil.MeterValueInput
		if hasMeterValue {
			metervalues = []testutil.MeterValueInput{
				{
					Timestamp: timestamp,
					SampledValue: []testutil.SampledValueInput{
						{Value: value},
					},
				},
			}
		}

		built, buildErr := testutil.BuildMeterValues(metervalues)
		if buildErr != nil {
			// ocpp16types owns the rules of this class.
			return
		}

		req, err := mv.Req(mv.ReqInput{
			ConnectorId:   connectorId,
			TransactionId: transactionIdPtr,
			MeterValue:    built,
		})
		if err != nil {
			if !errors.Is(err, types.ErrInvalidValue) && !errors.Is(err, types.ErrEmptyValue) {
				t.Fatalf(
					"error = %v, want wrapping ErrEmptyValue or ErrInvalidValue",
					err,
				)
			}

			return
		}

		if connectorId < 0 || connectorId > math.MaxInt32 {
			t.Fatalf("Req succeeded with connectorId=%d", connectorId)
		}

		if got := req.ConnectorId.Value(); got != int32(connectorId) {
			t.Fatalf("ConnectorId = %d, want %d", got, connectorId)
		}

		if hasTransactionId {
			if req.TransactionId == nil {
				t.Fatal("TransactionId = nil, want non-nil")
			}

			if transactionId < math.MinInt32 || transactionId > math.MaxInt32 {
				t.Fatalf("Req succeeded with transactionId=%d", transactionId)
			}

			if got := req.TransactionId.Value(); got != int32(transactionId) {
				t.Fatalf("TransactionId = %d, want %d", got, transactionId)
			}
		} else if req.TransactionId != nil {
			t.Fatal("TransactionId != nil, want nil")
		}

		if len(req.MeterValue) == 0 {
			t.Fatal("MeterValue is empty, want at least one")
		}

		if req.MeterValue[0].Timestamp().Value().Location() != time.UTC {
			t.Fatalf(
				"MeterValue[0].Timestamp location = %v, want UTC",
				req.MeterValue[0].Timestamp().Value().Location(),
			)
		}

		if len(req.MeterValue[0].SampledValue()) == 0 {
			t.Fatal("SampledValue is empty, want at least one")
		}
	})
}
