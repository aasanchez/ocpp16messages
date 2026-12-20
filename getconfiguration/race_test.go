//go:build !functional && !integration

package getconfiguration_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// firstIndex is the index of the first element of a list.
	firstIndex = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_GetConfigurationReq(t *testing.T) {
	t.Parallel()

	fields := getconfiguration.ReqFields{
		Key: []types.CiString50Type{
			testutil.CiString50(sampleConfigurationKey),
		},
	}
	req := getconfiguration.NewReq(fields)

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			value := strconv.Itoa(iteration)
			fields.Key[firstIndex] = testutil.CiString50(value)

			return nil
		}

		got := req.Key()[firstIndex].String()
		if got != sampleConfigurationKey {
			return fmt.Errorf(
				"%w: Key()[0] = %q, want HeartbeatInterval",
				errChanged, got,
			)
		}

		return nil
	})
}

func TestRace_GetConfigurationConf(t *testing.T) {
	t.Parallel()

	fields := getconfiguration.ConfFields{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{Key: sampleConfigurationKey, Readonly: false, Value: nil},
		}),
		UnknownKey: []types.CiString50Type{testutil.CiString50("Vendor")},
	}
	conf := getconfiguration.NewConf(fields)

	testutil.RunConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			value := strconv.Itoa(iteration)
			fields.UnknownKey[firstIndex] = testutil.CiString50(value)
			fields.ConfigurationKey[firstIndex] = types.KeyValue{}

			return nil
		}

		if got := conf.UnknownKey()[firstIndex].String(); got != "Vendor" {
			return fmt.Errorf(
				"%w: UnknownKey()[0] = %q, want Vendor",
				errChanged, got,
			)
		}

		_ = conf.ConfigurationKey()[firstIndex].Key()

		return nil
	})
}
