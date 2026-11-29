//go:build bench

package benchmark

import (
	"strconv"
	"testing"

	types "github.com/aasanchez/ocpp16types"
)

// Benchmarks are opt-in; run with `make test-bench`.

const (
	maxIntegerPlusOne = 2147483648
	outOfRangeBase    = 2147483650
	outOfRangeModulo  = 10
	integerSample     = 12345
	ciStringSample    = "RFID-ABC123"
)

func BenchmarkNewCiString20Type(b *testing.B) {
	const sample = "RFID-ABC1234567890"

	for i := 0; i < b.N; i++ {
		err := runBenchmarkCiString(sample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewCiString20Type_InvalidNonASCII(b *testing.B) {
	const sample = "bad\x01value"

	for i := 0; i < b.N; i++ {
		_, _ = types.NewCiString20Type(sample)
	}
}

func BenchmarkNewInteger(b *testing.B) {
	for i := 0; i < b.N; i++ {
		err := runBenchmarkInteger(i % maxIntegerPlusOne)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewInteger_OutOfRange(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = types.NewInteger(outOfRangeBase + (i % outOfRangeModulo))
	}
}

func BenchmarkIntegerString(b *testing.B) {
	val, _ := types.NewInteger(integerSample)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = val.String()
	}
}

func BenchmarkCiStringString(b *testing.B) {
	cs, _ := types.NewCiString20Type(ciStringSample)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cs.String()
	}
}

// Provide a varied set of numeric strings to parse into integers.
func BenchmarkNewInteger_ParseStrings(b *testing.B) {
	inputs := []string{"0", "123", "65535", "99999", "-1"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := inputs[i%len(inputs)]
		err := runBenchmarkInteger(parseStringToInt(s))
		if err != nil {
			// ignore errors; this benchmark includes invalid inputs
			_ = err
		}
	}
}

func parseStringToInt(s string) int {
	v, _ := strconv.Atoi(s)

	return v
}

func runBenchmarkCiString(value string) error {
	_, err := types.NewCiString20Type(value)
	return err
}

func runBenchmarkInteger(value int) error {
	_, err := types.NewInteger(value)
	return err
}
