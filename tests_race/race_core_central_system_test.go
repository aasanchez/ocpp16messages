//go:build race

package race

import (
	"fmt"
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
		Key: []types.CiString50Type{testutil.CiString50("HeartbeatInterval")},
	}
	req := getconfiguration.NewReq(fields)

	runConcurrent(t, raceWorkers, raceIterations, func(worker, iteration int) error {
		if worker == 0 {
			fields.Key[0] = testutil.CiString50(fmt.Sprint(iteration))

			return nil
		}

		if got := req.Key()[0].String(); got != "HeartbeatInterval" {
			return fmt.Errorf("Key()[0] = %q, want HeartbeatInterval", got)
		}

		return nil
	})
}

func TestRace_GetConfigurationConf(t *testing.T) {
	t.Parallel()

	fields := getconfiguration.ConfFields{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{Key: "HeartbeatInterval", Readonly: false, Value: nil},
		}),
		UnknownKey: []types.CiString50Type{testutil.CiString50("Vendor")},
	}
	conf := getconfiguration.NewConf(fields)

	runConcurrent(t, raceWorkers, raceIterations, func(worker, iteration int) error {
		if worker == 0 {
			fields.UnknownKey[0] = testutil.CiString50(fmt.Sprint(iteration))
			fields.ConfigurationKey[0] = types.KeyValue{}

			return nil
		}

		if got := conf.UnknownKey()[0].String(); got != "Vendor" {
			return fmt.Errorf("UnknownKey()[0] = %q, want Vendor", got)
		}

		_ = conf.ConfigurationKey()[0].Key()

		return nil
	})
}

func TestRace_RemoteStartTransactionReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(1)
	fields := rst.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           testutil.IdToken("TAG-1"),
		ChargingProfile: nil,
	}

	req, err := rst.NewReq(fields)
	if err != nil {
		t.Fatalf("remotestarttransaction.NewReq: %v", err)
	}

	runConcurrent(t, raceWorkers, raceIterations, func(worker, iteration int) error {
		if worker == 0 {
			*fields.ConnectorId = testutil.Integer(iteration)

			return nil
		}

		if got := req.ConnectorId().Value(); got != 1 {
			return fmt.Errorf("ConnectorId() = %d, want 1", got)
		}

		return nil
	})
}

// TestRace_CentralSystemValueMessages builds the Central System Core
// messages that hold only values, with no pointer or list, from many
// goroutines at once.
func TestRace_CentralSystemValueMessages(t *testing.T) {
	t.Parallel()

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_ = clearcache.NewReq()
		_ = changeconfiguration.NewReq(changeconfiguration.ReqFields{
			Key:   testutil.CiString50("HeartbeatInterval"),
			Value: testutil.CiString500("300"),
		})
		_ = remotestoptransaction.NewReq(remotestoptransaction.ReqFields{
			TransactionId: testutil.Integer(1),
		})

		_, err := changeavailability.NewReq(changeavailability.ReqFields{
			ConnectorId: testutil.Integer(0),
			Type:        types.AvailabilityTypeOperative,
		})
		if err != nil {
			return fmt.Errorf("changeavailability.NewReq: %w", err)
		}

		_, err = unlockconnector.NewReq(unlockconnector.ReqFields{
			ConnectorId: testutil.Integer(1),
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
	})
}
