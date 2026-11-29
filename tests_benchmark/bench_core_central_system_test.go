//go:build bench

package benchmark

import (
	"testing"

	gconf "github.com/aasanchez/ocpp16messages/getconfiguration"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

// The benchmarks below measure the GetConfiguration constructors, which copy
// their lists.

const manyKeys = 25

func BenchmarkGetConfigurationReq_SingleKey(b *testing.B) {
	b.ReportAllocs()

	fields := gconf.ReqFields{
		Key: []types.CiString50Type{testutil.CiString50("HeartbeatInterval")},
	}

	for b.Loop() {
		_ = gconf.NewReq(fields)
	}
}

func BenchmarkGetConfigurationReq_25Keys(b *testing.B) {
	b.ReportAllocs()

	keys := make([]types.CiString50Type, 0, manyKeys)
	for range manyKeys {
		keys = append(keys, testutil.CiString50("HeartbeatInterval"))
	}

	fields := gconf.ReqFields{Key: keys}

	for b.Loop() {
		_ = gconf.NewReq(fields)
	}
}

func BenchmarkGetConfigurationConf_ManyKeys(b *testing.B) {
	b.ReportAllocs()

	value := "60"

	configurationKeys := make([]testutil.KeyValueInput, 0, manyKeys)
	unknownKeys := make([]types.CiString50Type, 0, manyKeys)

	for range manyKeys {
		configurationKeys = append(configurationKeys, testutil.KeyValueInput{
			Key:      "HeartbeatInterval",
			Readonly: false,
			Value:    &value,
		})
		unknownKeys = append(unknownKeys, testutil.CiString50("UnknownKey"))
	}

	fields := gconf.ConfFields{
		ConfigurationKey: testutil.KeyValues(configurationKeys),
		UnknownKey:       unknownKeys,
	}

	for b.Loop() {
		_ = gconf.NewConf(fields)
	}
}
