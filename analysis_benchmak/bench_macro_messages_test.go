//go:build bench

package benchmark

import (
	"testing"

	stt "github.com/aasanchez/ocpp16messages/starttransaction"
	types "github.com/aasanchez/ocpp16types"
)

var (
	sinkStartTxCustom    stt.Req
	sinkStartTxPrimitive primitiveStartTransactionReq
)

// buildStartTransactionReq builds each field from raw input with the
// constructors of ocpp16types, then the message, so the benchmark measures
// the same checks as BenchmarkStartTransactionReq_PrimitiveValidated.
func buildStartTransactionReq(
	input primitiveStartTransactionReq,
) (stt.Req, error) {
	connectorId, err := types.NewInteger(input.ConnectorId)
	if err != nil {
		return stt.Req{}, err
	}

	idTag, err := types.NewCiString20Type(input.IdTag)
	if err != nil {
		return stt.Req{}, err
	}

	meterStart, err := types.NewInteger(input.MeterStart)
	if err != nil {
		return stt.Req{}, err
	}

	timestamp, err := types.NewDateTime(input.Timestamp)
	if err != nil {
		return stt.Req{}, err
	}

	reservationId, err := types.NewInteger(*input.ReservationId)
	if err != nil {
		return stt.Req{}, err
	}

	return stt.NewReq(stt.ReqFields{
		ConnectorId:   connectorId,
		IdTag:         types.NewIdToken(idTag),
		MeterStart:    meterStart,
		ReservationId: &reservationId,
		Timestamp:     timestamp,
	})
}

func BenchmarkStartTransactionReq_Custom(b *testing.B) {
	b.ReportAllocs()

	reservationId := 42
	input := primitiveStartTransactionReq{
		ConnectorId:   1,
		IdTag:         "TAG-123",
		MeterStart:    100,
		Timestamp:     benchmarkTimestamp,
		ReservationId: &reservationId,
	}

	for i := 0; i < b.N; i++ {
		message, err := buildStartTransactionReq(input)
		if err != nil {
			b.Fatal(err)
		}

		sinkStartTxCustom = message
	}
}

func BenchmarkStartTransactionReq_PrimitiveDirect(b *testing.B) {
	b.ReportAllocs()

	reservationId := 42
	input := primitiveStartTransactionReq{
		ConnectorId:   1,
		IdTag:         "TAG-123",
		MeterStart:    100,
		Timestamp:     benchmarkTimestamp,
		ReservationId: &reservationId,
	}

	for i := 0; i < b.N; i++ {
		sinkStartTxPrimitive = input
	}
}

func BenchmarkStartTransactionReq_PrimitiveValidated(b *testing.B) {
	b.ReportAllocs()

	reservationId := 42
	input := primitiveStartTransactionReq{
		ConnectorId:   1,
		IdTag:         "TAG-123",
		MeterStart:    100,
		Timestamp:     benchmarkTimestamp,
		ReservationId: &reservationId,
	}

	for i := 0; i < b.N; i++ {
		if err := validatePrimitiveStartTransactionReq(input); err != nil {
			b.Fatal(err)
		}

		sinkStartTxPrimitive = input
	}
}
