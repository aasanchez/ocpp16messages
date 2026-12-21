//go:build !functional && !integration

package benchmark

import (
	"testing"

	gconf "github.com/evcorehq/ocpp16messages/getconfiguration"
	types "github.com/evcorehq/ocpp16types"
)

func BenchmarkGetConfigurationReq_Custom_1(b *testing.B) {
	benchmarkGetConfigurationCustom(b, scaleOne)
}

func BenchmarkGetConfigurationReq_Custom_25(b *testing.B) {
	benchmarkGetConfigurationCustom(b, scaleTwentyFive)
}

func BenchmarkGetConfigurationReq_Custom_100(b *testing.B) {
	benchmarkGetConfigurationCustom(b, scaleOneHundred)
}

func BenchmarkGetConfigurationReq_Custom_250(b *testing.B) {
	benchmarkGetConfigurationCustom(b, scaleTwoHundred)
}

func BenchmarkGetConfigurationReq_Custom_500(b *testing.B) {
	benchmarkGetConfigurationCustom(b, scaleFiveHundred)
}

func BenchmarkGetConfigurationReq_Custom_1000(b *testing.B) {
	benchmarkGetConfigurationCustom(b, scaleOneThousand)
}

func BenchmarkGetConfigurationReq_PrimitiveDirect_1(b *testing.B) {
	benchmarkGetConfigurationPrimitiveDirect(b, scaleOne)
}

func BenchmarkGetConfigurationReq_PrimitiveDirect_25(b *testing.B) {
	benchmarkGetConfigurationPrimitiveDirect(b, scaleTwentyFive)
}

func BenchmarkGetConfigurationReq_PrimitiveDirect_100(b *testing.B) {
	benchmarkGetConfigurationPrimitiveDirect(b, scaleOneHundred)
}

func BenchmarkGetConfigurationReq_PrimitiveDirect_250(b *testing.B) {
	benchmarkGetConfigurationPrimitiveDirect(b, scaleTwoHundred)
}

func BenchmarkGetConfigurationReq_PrimitiveDirect_500(b *testing.B) {
	benchmarkGetConfigurationPrimitiveDirect(b, scaleFiveHundred)
}

func BenchmarkGetConfigurationReq_PrimitiveDirect_1000(b *testing.B) {
	benchmarkGetConfigurationPrimitiveDirect(b, scaleOneThousand)
}

func BenchmarkGetConfigurationReq_PrimitiveValidated_1(b *testing.B) {
	benchmarkGetConfigurationPrimitiveValidated(b, scaleOne)
}

func BenchmarkGetConfigurationReq_PrimitiveValidated_25(b *testing.B) {
	benchmarkGetConfigurationPrimitiveValidated(b, scaleTwentyFive)
}

func BenchmarkGetConfigurationReq_PrimitiveValidated_100(b *testing.B) {
	benchmarkGetConfigurationPrimitiveValidated(b, scaleOneHundred)
}

func BenchmarkGetConfigurationReq_PrimitiveValidated_250(b *testing.B) {
	benchmarkGetConfigurationPrimitiveValidated(b, scaleTwoHundred)
}

func BenchmarkGetConfigurationReq_PrimitiveValidated_500(b *testing.B) {
	benchmarkGetConfigurationPrimitiveValidated(b, scaleFiveHundred)
}

func BenchmarkGetConfigurationReq_PrimitiveValidated_1000(b *testing.B) {
	benchmarkGetConfigurationPrimitiveValidated(b, scaleOneThousand)
}

// buildGetConfigurationReq builds each key from raw input with
// types.NewCiString50Type, then the message, so the benchmark measures the
// same checks as benchmarkGetConfigurationPrimitiveValidated.
func buildGetConfigurationReq(input []string) (gconf.Req, error) {
	keys := make([]types.CiString50Type, len(input))

	for index, value := range input {
		key, err := types.NewCiString50Type(value)
		if err != nil {
			return gconf.Req{}, err
		}

		keys[index] = key
	}

	return gconf.NewReq(gconf.ReqFields{Key: keys}), nil
}

func benchmarkGetConfigurationCustom(b *testing.B, size int) {
	b.Helper()
	b.ReportAllocs()

	input := makeConfigurationKeys(size)

	for b.Loop() {
		message, err := buildGetConfigurationReq(input)
		if err != nil {
			b.Fatal(err)
		}

		_ = message
	}
}

func benchmarkGetConfigurationPrimitiveDirect(b *testing.B, size int) {
	b.Helper()
	b.ReportAllocs()

	input := primitiveGetConfigurationReq{Key: makeConfigurationKeys(size)}

	for b.Loop() {
		_ = keep(input)
	}
}

func benchmarkGetConfigurationPrimitiveValidated(b *testing.B, size int) {
	b.Helper()
	b.ReportAllocs()

	input := primitiveGetConfigurationReq{Key: makeConfigurationKeys(size)}

	for b.Loop() {
		err := validatePrimitiveGetConfigurationReq(input)
		if err != nil {
			b.Fatal(err)
		}

		_ = keep(input)
	}
}
