//go:build !functional && !integration

package benchmark

import (
	"fmt"
	"testing"

	stt "github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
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

	message, err := stt.NewReq(stt.ReqFields{
		ConnectorId:   connectorId,
		IdTag:         types.NewIdToken(idTag),
		MeterStart:    meterStart,
		ReservationId: &reservationId,
		Timestamp:     timestamp,
	})
	if err != nil {
		return stt.Req{}, fmt.Errorf("StartTransaction.req: %w", err)
	}

	return message, nil
}

func BenchmarkStartTransactionReq_Custom(b *testing.B) {
	b.ReportAllocs()

	input := startTransactionInput()

	for b.Loop() {
		message, err := buildStartTransactionReq(input)
		if err != nil {
			b.Fatal(err)
		}

		_ = message
	}
}

func BenchmarkStartTransactionReq_PrimitiveDirect(b *testing.B) {
	b.ReportAllocs()

	input := startTransactionInput()

	for b.Loop() {
		_ = keep(input)
	}
}

func BenchmarkStartTransactionReq_PrimitiveValidated(b *testing.B) {
	b.ReportAllocs()

	input := startTransactionInput()

	for b.Loop() {
		err := validatePrimitiveStartTransactionReq(input)
		if err != nil {
			b.Fatal(err)
		}

		_ = keep(input)
	}
}

// startTransactionInput returns the raw StartTransaction.req input of the
// macro benchmarks.
func startTransactionInput() primitiveStartTransactionReq {
	const (
		connectorId   = 1
		idTag         = "TAG-123"
		meterStart    = 100
		reservationId = 42
	)

	reservation := reservationId

	return primitiveStartTransactionReq{
		ConnectorId:   connectorId,
		IdTag:         idTag,
		MeterStart:    meterStart,
		Timestamp:     benchmarkTimestamp,
		ReservationId: &reservation,
	}
}
