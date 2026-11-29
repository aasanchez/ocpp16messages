//go:build race

package race

import (
	"fmt"
	"testing"

	ccp "github.com/aasanchez/ocpp16messages/clearchargingprofile"
	csc "github.com/aasanchez/ocpp16messages/getcompositeschedule"
	gconf "github.com/aasanchez/ocpp16messages/getconfiguration"
	gd "github.com/aasanchez/ocpp16messages/getdiagnostics"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	rst "github.com/aasanchez/ocpp16messages/remotestarttransaction"
	rn "github.com/aasanchez/ocpp16messages/reservenow"
	sl "github.com/aasanchez/ocpp16messages/sendlocallist"
	scp "github.com/aasanchez/ocpp16messages/setchargingprofile"
	tm "github.com/aasanchez/ocpp16messages/triggermessage"
	uf "github.com/aasanchez/ocpp16messages/updatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

func TestRace_TriggerMessageReq(t *testing.T) {
	t.Parallel()

	requestedMessage := types.MessageTriggerHeartbeat.String()
	connectorId := 1
	input := tm.ReqInput{
		RequestedMessage: requestedMessage,
		ConnectorId:      &connectorId,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := tm.Req(input)
		if err != nil {
			return fmt.Errorf("triggermessage.Req: %w", err)
		}
		return nil
	})
}

func TestRace_RemoteStartTransactionReq(t *testing.T) {
	t.Parallel()

	connectorId := 1
	input := rst.ReqInput{
		IdTag:       "TAG-1",
		ConnectorId: &connectorId,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := rst.Req(input)
		if err != nil {
			return fmt.Errorf("remotestarttransaction.Req: %w", err)
		}
		return nil
	})
}

func TestRace_ReserveNowReq(t *testing.T) {
	t.Parallel()

	parentIdTag := "PARENT-1"
	input := rn.ReqInput{
		ReservationId: 1,
		ConnectorId:   1,
		IdTag:         "TAG-1",
		ExpiryDate:    "2025-01-02T16:00:00Z",
		ParentIdTag:   &parentIdTag,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := rn.Req(input)
		if err != nil {
			return fmt.Errorf("reservenow.Req: %w", err)
		}
		return nil
	})
}

func TestRace_UpdateFirmwareReq(t *testing.T) {
	t.Parallel()

	retries := 3
	retryInterval := 60
	input := uf.ReqInput{
		Location:      "https://example.com/firmware.bin",
		RetrieveDate:  "2025-01-02T15:00:00Z",
		Retries:       &retries,
		RetryInterval: &retryInterval,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := uf.Req(input)
		if err != nil {
			return fmt.Errorf("updatefirmware.Req: %w", err)
		}
		return nil
	})
}

func TestRace_GetDiagnosticsReq(t *testing.T) {
	t.Parallel()

	retries := 3
	retryInterval := 60
	startTime := "2025-01-02T15:00:00Z"
	stopTime := "2025-01-02T16:00:00Z"

	input := gd.ReqInput{
		Location:      "https://example.com/upload",
		Retries:       &retries,
		RetryInterval: &retryInterval,
		StartTime:     &startTime,
		StopTime:      &stopTime,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := gd.Req(input)
		if err != nil {
			return fmt.Errorf("getdiagnostics.Req: %w", err)
		}
		return nil
	})
}

func TestRace_GetDiagnosticsConf(t *testing.T) {
	t.Parallel()

	fileName := "diagnostics.log"
	input := gd.ConfInput{FileName: &fileName}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := gd.Conf(input)
		if err != nil {
			return fmt.Errorf("getdiagnostics.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_GetConfigurationReq(t *testing.T) {
	t.Parallel()

	keys := []string{"HeartbeatInterval"}
	input := gconf.ReqInput{Key: keys}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := gconf.Req(input)
		if err != nil {
			return fmt.Errorf("getconfiguration.Req: %w", err)
		}
		return nil
	})
}

func TestRace_GetConfigurationConf(t *testing.T) {
	t.Parallel()

	value := "60"
	configKeys := []testutil.KeyValueInput{
		{Key: "HeartbeatInterval", Readonly: false, Value: &value},
	}
	unknownKeys := []string{"UnknownKey"}

	input := gconf.ConfInput{
		ConfigurationKey: testutil.KeyValues(configKeys),
		UnknownKey:       unknownKeys,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := gconf.Conf(input)
		if err != nil {
			return fmt.Errorf("getconfiguration.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_GetCompositeScheduleReq(t *testing.T) {
	t.Parallel()

	unit := types.ChargingRateUnitTypeW.String()
	input := csc.ReqInput{
		ConnectorId:      0,
		Duration:         60,
		ChargingRateUnit: &unit,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := csc.Req(input)
		if err != nil {
			return fmt.Errorf("getcompositeschedule.Req: %w", err)
		}
		return nil
	})
}

func TestRace_GetCompositeScheduleConf(t *testing.T) {
	t.Parallel()

	connectorId := 0
	scheduleStart := "2025-01-02T15:00:00Z"

	duration := 60
	minChargingRate := 0.0
	periods := []testutil.ChargingSchedulePeriodInput{{StartPeriod: 0, Limit: 16}}
	chargingScheduleInput := testutil.ChargingScheduleInput{
		Duration:               &duration,
		ChargingRateUnit:       types.ChargingRateUnitTypeW.String(),
		ChargingSchedulePeriod: periods,
		MinChargingRate:        &minChargingRate,
		StartSchedule:          &scheduleStart,
	}

	input := csc.ConfInput{
		Status:           "Accepted",
		ConnectorId:      &connectorId,
		ScheduleStart:    &scheduleStart,
		ChargingSchedule: new(testutil.ChargingSchedule(chargingScheduleInput)),
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := csc.Conf(input)
		if err != nil {
			return fmt.Errorf("getcompositeschedule.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_ClearChargingProfileReq(t *testing.T) {
	t.Parallel()

	id := 1
	connectorId := 0
	stackLevel := 0
	purpose := types.ChargingProfilePurposeTypeTxProfile.String()

	input := ccp.ReqInput{
		Id:                     &id,
		ConnectorId:            &connectorId,
		ChargingProfilePurpose: &purpose,
		StackLevel:             &stackLevel,
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := ccp.Req(input)
		if err != nil {
			return fmt.Errorf("clearchargingprofile.Req: %w", err)
		}
		return nil
	})
}

func TestRace_SendLocalListReq(t *testing.T) {
	t.Parallel()

	authList := []testutil.AuthorizationDataInput{
		{IdTag: "TAG-1"},
	}

	input := sl.ReqInput{
		ListVersion:            1,
		LocalAuthorizationList: testutil.AuthorizationDataList(authList),
		UpdateType:             types.UpdateTypeFull.String(),
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := sl.Req(input)
		if err != nil {
			return fmt.Errorf("sendlocallist.Req: %w", err)
		}
		return nil
	})
}

func TestRace_SendLocalListConf(t *testing.T) {
	t.Parallel()

	input := sl.ConfInput{Status: types.UpdateStatusAccepted.String()}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := sl.Conf(input)
		if err != nil {
			return fmt.Errorf("sendlocallist.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_SetChargingProfileReq(t *testing.T) {
	t.Parallel()

	duration := 60
	scheduleStart := "2025-01-02T15:00:00Z"
	minChargingRate := 0.0
	periods := []testutil.ChargingSchedulePeriodInput{{StartPeriod: 0, Limit: 16}}

	scheduleInput := testutil.ChargingScheduleInput{
		Duration:               &duration,
		ChargingRateUnit:       types.ChargingRateUnitTypeW.String(),
		ChargingSchedulePeriod: periods,
		MinChargingRate:        &minChargingRate,
		StartSchedule:          &scheduleStart,
	}

	profileInput := testutil.ChargingProfileInput{
		ChargingProfileId:      1,
		TransactionId:          nil,
		StackLevel:             0,
		ChargingProfilePurpose: types.ChargingProfilePurposeTypeTxProfile.String(),
		ChargingProfileKind:    types.ChargingProfileKindTypeAbsolute.String(),
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       scheduleInput,
	}

	input := scp.ReqInput{
		ConnectorId:        0,
		CsChargingProfiles: testutil.ChargingProfile(profileInput),
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := scp.Req(input)
		if err != nil {
			return fmt.Errorf("setchargingprofile.Req: %w", err)
		}
		return nil
	})
}

func TestRace_SetChargingProfileConf(t *testing.T) {
	t.Parallel()

	input := scp.ConfInput{
		Status: types.ChargingProfileStatusAccepted.String(),
	}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := scp.Conf(input)
		if err != nil {
			return fmt.Errorf("setchargingprofile.Conf: %w", err)
		}
		return nil
	})
}
