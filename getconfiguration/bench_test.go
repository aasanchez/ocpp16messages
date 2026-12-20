//go:build !functional && !integration

package getconfiguration_test

import (
	"testing"

	gconf "github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const manyKeys = 25

func BenchmarkGetConfigurationReq_SingleKey(b *testing.B) {
	b.ReportAllocs()

	fields := gconf.ReqFields{
		Key: []types.CiString50Type{
			testutil.CiString50(sampleConfigurationKey),
		},
	}

	for b.Loop() {
		_ = gconf.NewReq(fields)
	}
}

func BenchmarkGetConfigurationReq_25Keys(b *testing.B) {
	b.ReportAllocs()

	keys := make([]types.CiString50Type, manyKeys)
	for index := range keys {
		keys[index] = testutil.CiString50(sampleConfigurationKey)
	}

	fields := gconf.ReqFields{Key: keys}

	for b.Loop() {
		_ = gconf.NewReq(fields)
	}
}

func BenchmarkGetConfigurationConf_ManyKeys(b *testing.B) {
	b.ReportAllocs()

	value := "60"

	configurationKeys := make([]testutil.KeyValueInput, manyKeys)
	unknownKeys := make([]types.CiString50Type, manyKeys)

	for index := range manyKeys {
		configurationKeys[index] = testutil.KeyValueInput{
			Key:      sampleConfigurationKey,
			Readonly: false,
			Value:    &value,
		}
		unknownKeys[index] = testutil.CiString50("UnknownKey")
	}

	fields := gconf.ConfFields{
		ConfigurationKey: testutil.KeyValues(configurationKeys),
		UnknownKey:       unknownKeys,
	}

	for b.Loop() {
		_ = gconf.NewConf(fields)
	}
}

// Sample wire values that the benchmarks share.
const (
	// sampleConfigurationKey is a standard configuration key.
	sampleConfigurationKey = "HeartbeatInterval"
)
