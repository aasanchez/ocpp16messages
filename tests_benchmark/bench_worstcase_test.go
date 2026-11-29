//go:build bench

package benchmark

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	stp "github.com/aasanchez/ocpp16messages/stoptransaction"
)

func BenchmarkStopTransactionReq_LargeTransactionData(b *testing.B) {
	b.ReportAllocs()

	const metervaluesCount = 10
	const sampledValuesCount = 10

	var sampledValues []testutil.SampledValueInput
	for i := 0; i < sampledValuesCount; i++ {
		sampledValues = append(sampledValues, testutil.SampledValueInput{Value: sampleValue})
	}

	var transactionData []testutil.MeterValueInput
	for i := 0; i < metervaluesCount; i++ {
		transactionData = append(transactionData, testutil.MeterValueInput{
			Timestamp:    sampleTimestamp,
			SampledValue: sampledValues,
		})
	}

	input := stp.ReqInput{
		TransactionId:   1,
		IdTag:           nil,
		MeterStop:       100,
		Timestamp:       sampleTimestamp,
		Reason:          nil,
		TransactionData: testutil.MeterValues(transactionData),
	}

	for i := 0; i < b.N; i++ {
		if _, err := stp.Req(input); err != nil {
			b.Fatal(err)
		}
	}
}
