//go:build !functional && !integration

package benchmark

import (
	"fmt"
	"testing"

	sll "github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

func BenchmarkSendLocalListReq_Custom_1(b *testing.B) {
	benchmarkSendLocalListCustom(b, scaleOne)
}

func BenchmarkSendLocalListReq_Custom_25(b *testing.B) {
	benchmarkSendLocalListCustom(b, scaleTwentyFive)
}

func BenchmarkSendLocalListReq_Custom_100(b *testing.B) {
	benchmarkSendLocalListCustom(b, scaleOneHundred)
}

func BenchmarkSendLocalListReq_Custom_250(b *testing.B) {
	benchmarkSendLocalListCustom(b, scaleTwoHundred)
}

func BenchmarkSendLocalListReq_Custom_500(b *testing.B) {
	benchmarkSendLocalListCustom(b, scaleFiveHundred)
}

func BenchmarkSendLocalListReq_Custom_1000(b *testing.B) {
	benchmarkSendLocalListCustom(b, scaleOneThousand)
}

func BenchmarkSendLocalListReq_PrimitiveDirect_1(b *testing.B) {
	benchmarkSendLocalListPrimitiveDirect(b, scaleOne)
}

func BenchmarkSendLocalListReq_PrimitiveDirect_25(b *testing.B) {
	benchmarkSendLocalListPrimitiveDirect(b, scaleTwentyFive)
}

func BenchmarkSendLocalListReq_PrimitiveDirect_100(b *testing.B) {
	benchmarkSendLocalListPrimitiveDirect(b, scaleOneHundred)
}

func BenchmarkSendLocalListReq_PrimitiveDirect_250(b *testing.B) {
	benchmarkSendLocalListPrimitiveDirect(b, scaleTwoHundred)
}

func BenchmarkSendLocalListReq_PrimitiveDirect_500(b *testing.B) {
	benchmarkSendLocalListPrimitiveDirect(b, scaleFiveHundred)
}

func BenchmarkSendLocalListReq_PrimitiveDirect_1000(b *testing.B) {
	benchmarkSendLocalListPrimitiveDirect(b, scaleOneThousand)
}

func BenchmarkSendLocalListReq_PrimitiveValidated_1(b *testing.B) {
	benchmarkSendLocalListPrimitiveValidated(b, scaleOne)
}

func BenchmarkSendLocalListReq_PrimitiveValidated_25(b *testing.B) {
	benchmarkSendLocalListPrimitiveValidated(b, scaleTwentyFive)
}

func BenchmarkSendLocalListReq_PrimitiveValidated_100(b *testing.B) {
	benchmarkSendLocalListPrimitiveValidated(b, scaleOneHundred)
}

func BenchmarkSendLocalListReq_PrimitiveValidated_250(b *testing.B) {
	benchmarkSendLocalListPrimitiveValidated(b, scaleTwoHundred)
}

func BenchmarkSendLocalListReq_PrimitiveValidated_500(b *testing.B) {
	benchmarkSendLocalListPrimitiveValidated(b, scaleFiveHundred)
}

func BenchmarkSendLocalListReq_PrimitiveValidated_1000(b *testing.B) {
	benchmarkSendLocalListPrimitiveValidated(b, scaleOneThousand)
}

// buildSendLocalListReq builds each AuthorizationData from raw input with
// types.NewCiString20Type, types.NewIdToken and types.NewAuthorizationData,
// then the message, so the benchmark measures the same checks as
// benchmarkSendLocalListPrimitiveValidated.
func buildSendLocalListReq(
	input primitiveSendLocalListReq,
) (sll.Req, error) {
	listVersion, err := types.NewInteger(input.ListVersion)
	if err != nil {
		return sll.Req{}, err
	}

	updateType, err := types.ParseUpdateType(input.UpdateType)
	if err != nil {
		return sll.Req{}, err
	}

	list, err := buildAuthorizationList(input.LocalAuthorizationList)
	if err != nil {
		return sll.Req{}, err
	}

	message, err := sll.NewReq(sll.ReqFields{
		ListVersion:            listVersion,
		LocalAuthorizationList: list,
		UpdateType:             updateType,
	})
	if err != nil {
		return sll.Req{}, fmt.Errorf("SendLocalList.req: %w", err)
	}

	return message, nil
}

// buildAuthorizationList builds one AuthorizationData for each raw entry.
func buildAuthorizationList(
	entries []primitiveAuthorizationDataInput,
) ([]types.AuthorizationData, error) {
	list := make([]types.AuthorizationData, len(entries))

	for index, entry := range entries {
		ciString, err := types.NewCiString20Type(entry.IdTag)
		if err != nil {
			return nil, err
		}

		authorizationData, err := types.NewAuthorizationData(
			types.AuthorizationDataFields{
				IdTag:     types.NewIdToken(ciString),
				IdTagInfo: nil,
			},
		)
		if err != nil {
			return nil, err
		}

		list[index] = authorizationData
	}

	return list, nil
}

func benchmarkSendLocalListCustom(b *testing.B, size int) {
	b.Helper()
	b.ReportAllocs()

	input := primitiveSendLocalListInput(size)

	for b.Loop() {
		message, err := buildSendLocalListReq(input)
		if err != nil {
			b.Fatal(err)
		}

		_ = message
	}
}

func benchmarkSendLocalListPrimitiveDirect(b *testing.B, size int) {
	b.Helper()
	b.ReportAllocs()

	input := primitiveSendLocalListInput(size)

	for b.Loop() {
		_ = keep(input)
	}
}

func benchmarkSendLocalListPrimitiveValidated(b *testing.B, size int) {
	b.Helper()
	b.ReportAllocs()

	input := primitiveSendLocalListInput(size)

	for b.Loop() {
		err := validatePrimitiveSendLocalListReq(input)
		if err != nil {
			b.Fatal(err)
		}

		_ = keep(input)
	}
}

// primitiveSendLocalListInput holds a Differential update with size unique
// idTags and no idTagInfo, which section 6.43 allows.
func primitiveSendLocalListInput(size int) primitiveSendLocalListReq {
	const listVersion = 1

	return primitiveSendLocalListReq{
		ListVersion:            listVersion,
		LocalAuthorizationList: makePrimitiveAuthorizationInputs(size),
		UpdateType:             types.UpdateTypeDifferential.String(),
	}
}
