//go:build bench

package benchmark

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/authorize"
	"github.com/aasanchez/ocpp16messages/bootnotification"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/statusnotification"
	"github.com/aasanchez/ocpp16messages/stoptransaction"
	types "github.com/aasanchez/ocpp16types"
)

// The benchmarks below measure the constructors that check a rule or copy
// memory. A constructor that only stores its fields is not measured.

func BenchmarkAuthorizeConf(b *testing.B) {
	b.ReportAllocs()

	expiry := sampleTimestamp
	parent := "PARENT-1"
	fields := authorize.ConfFields{
		IdTagInfo: testutil.IdTagInfo(testutil.IdTagInfoInput{
			Status:      "Accepted",
			ExpiryDate:  &expiry,
			ParentIdTag: &parent,
		}),
	}

	for b.Loop() {
		_, err := authorize.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBootNotificationConf(b *testing.B) {
	b.ReportAllocs()

	fields := bootnotification.ConfFields{
		CurrentTime: testutil.DateTime(sampleTimestamp),
		Interval:    testutil.Integer(sampleInterval),
		Status:      types.RegistrationStatusAccepted,
	}

	for b.Loop() {
		_, err := bootnotification.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStatusNotificationReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	info := testutil.CiString50("info")
	timestamp := testutil.DateTime(sampleTimestamp)
	vendorId := testutil.CiString255("vendor")
	vendorErrorCode := testutil.CiString50("E1")
	fields := statusnotification.ReqFields{
		ConnectorId:     testutil.Integer(sampleId),
		ErrorCode:       types.ChargePointErrorCodeOtherError,
		Info:            &info,
		Status:          types.ChargePointStatusFaulted,
		Timestamp:       &timestamp,
		VendorId:        &vendorId,
		VendorErrorCode: &vendorErrorCode,
	}

	for b.Loop() {
		_, err := statusnotification.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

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
