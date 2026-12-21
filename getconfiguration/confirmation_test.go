//go:build !functional && !integration

package getconfiguration_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const testUnknown = "UnknownKey"

func configurationKeys() []types.KeyValue {
	return testutil.KeyValues([]testutil.KeyValueInput{
		{Key: testKey, Readonly: false, Value: nil},
	})
}

// A change to a list the caller passed in, or to a list an accessor
// returned, does not change the message.
func TestNewConf(t *testing.T) {
	t.Parallel()

	known := configurationKeys()
	unknownKeys := []types.CiString50Type{testutil.CiString50(testUnknown)}

	conf := getconfiguration.NewConf(getconfiguration.ConfFields{
		ConfigurationKey: known,
		UnknownKey:       unknownKeys,
	})

	changed := testutil.CiString50(testChanged)
	known[first] = types.NewKeyValue(types.KeyValueFields{
		Key: changed, Readonly: true, Value: nil,
	})
	unknownKeys[first] = changed
	conf.UnknownKey()[first] = changed

	if got := conf.ConfigurationKey()[first].Key().String(); got != testKey {
		t.Errorf(testutil.ErrorMismatch, testKey, got)
	}

	if got := conf.UnknownKey()[first].String(); got != testUnknown {
		t.Errorf(testutil.ErrorMismatch, testUnknown, got)
	}
}

func TestNewConf_Nil(t *testing.T) {
	t.Parallel()

	conf := getconfiguration.NewConf(getconfiguration.ConfFields{
		ConfigurationKey: nil,
		UnknownKey:       nil,
	})

	if conf.ConfigurationKey() != nil || conf.UnknownKey() != nil {
		t.Errorf("NewConf() = %+v, want nil lists", conf)
	}
}
