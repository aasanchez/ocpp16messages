//go:build race

package race

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/aasanchez/ocpp16messages/changeavailability"
	"github.com/aasanchez/ocpp16messages/changeconfiguration"
	"github.com/aasanchez/ocpp16messages/clearcache"
	"github.com/aasanchez/ocpp16messages/getconfiguration"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	rst "github.com/aasanchez/ocpp16messages/remotestarttransaction"
	"github.com/aasanchez/ocpp16messages/remotestoptransaction"
	"github.com/aasanchez/ocpp16messages/reset"
	"github.com/aasanchez/ocpp16messages/unlockconnector"
	types "github.com/aasanchez/ocpp16types"
)

// The tests below change the fields the caller passed in (worker 0) while
// the other workers read the message, as in race_core_charge_point_test.go.

func TestRace_GetConfigurationReq(t *testing.T) {
	t.Parallel()

	fields := getconfiguration.ReqFields{
		Key: []types.CiString50Type{
			testutil.CiString50(sampleConfigurationKey),
		},
	}
	req := getconfiguration.NewReq(fields)

	runConcurrent(t, func(worker, iteration int) error {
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

	runConcurrent(t, func(worker, iteration int) error {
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

func TestRace_RemoteStartTransactionReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(sampleId)
	fields := rst.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           testutil.IdToken(sampleIdTag),
		ChargingProfile: nil,
	}

	req, err := rst.NewReq(fields)
	if err != nil {
		t.Fatalf("remotestarttransaction.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ConnectorId = testutil.Integer(iteration)

			return nil
		}

		if got := req.ConnectorId().Value(); got != sampleId {
			return fmt.Errorf("%w: ConnectorId() = %d, want 1", errChanged, got)
		}

		return nil
	})
}

// TestRace_CentralSystemValueMessages builds the Central System Core
// messages that hold only values, with no pointer or list, from many
// goroutines at once.
func TestRace_CentralSystemValueMessages(t *testing.T) {
	t.Parallel()

	runConcurrent(t, func(_, _ int) error {
		_ = clearcache.NewReq()
		_ = changeconfiguration.NewReq(changeconfiguration.ReqFields{
			Key:   testutil.CiString50(sampleConfigurationKey),
			Value: testutil.CiString500("300"),
		})
		_ = remotestoptransaction.NewReq(remotestoptransaction.ReqFields{
			TransactionId: testutil.Integer(sampleId),
		})

		_, err := changeavailability.NewReq(changeavailability.ReqFields{
			ConnectorId: testutil.Integer(sampleZero),
			Type:        types.AvailabilityTypeOperative,
		})
		if err != nil {
			return fmt.Errorf("changeavailability.NewReq: %w", err)
		}

		return buildCentralSystemCheckedMessages()
	})
}

// buildCentralSystemCheckedMessages builds the value messages whose
// constructors check a rule.
func buildCentralSystemCheckedMessages() error {
	_, err := unlockconnector.NewReq(unlockconnector.ReqFields{
		ConnectorId: testutil.Integer(sampleId),
	})
	if err != nil {
		return fmt.Errorf("unlockconnector.NewReq: %w", err)
	}

	_, err = reset.NewReq(reset.ReqFields{Type: types.ResetTypeSoft})
	if err != nil {
		return fmt.Errorf("reset.NewReq: %w", err)
	}

	_, err = reset.NewConf(reset.ConfFields{
		Status: types.ResetStatusAccepted,
	})
	if err != nil {
		return fmt.Errorf("reset.NewConf: %w", err)
	}

	return nil
}
