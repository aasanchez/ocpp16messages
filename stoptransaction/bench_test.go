//go:build !functional && !integration

package stoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
)

// BenchmarkStopTransactionReq_LargeTransactionData measures the worst case:
// NewReq rebuilds and copies every MeterValue of transactionData.
func BenchmarkStopTransactionReq_LargeTransactionData(b *testing.B) {
	b.ReportAllocs()

	const meterValuesCount = 10

	const sampledValuesCount = 10

	sampledValues := make([]testutil.SampledValueInput, sampledValuesCount)
	for index := range sampledValues {
		sampledValues[index] = testutil.SampledValueInput{
			Value:     sampleValue,
			Context:   nil,
			Format:    nil,
			Measurand: nil,
			Phase:     nil,
			Location:  nil,
			Unit:      nil,
		}
	}

	transactionData := make([]testutil.MeterValueInput, meterValuesCount)
	for index := range transactionData {
		transactionData[index] = testutil.MeterValueInput{
			Timestamp:    sampleTimestamp,
			SampledValue: sampledValues,
		}
	}

	fields := stoptransaction.ReqFields{
		IdTag:           nil,
		MeterStop:       testutil.Integer(sampleMeterStop),
		Timestamp:       testutil.DateTime(sampleTimestamp),
		TransactionId:   testutil.Integer(sampleId),
		Reason:          nil,
		TransactionData: testutil.MeterValues(transactionData),
	}

	for b.Loop() {
		_, err := stoptransaction.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	sampleValue     = "12345"
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
	// sampleMeterStop is a meter value in Wh.
	sampleMeterStop = 100
)
