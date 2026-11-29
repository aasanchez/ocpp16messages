//go:build race

package race

import (
	"fmt"
	"testing"

	cc "github.com/aasanchez/ocpp16messages/cancelreservation"
	cpt "github.com/aasanchez/ocpp16messages/clearchargingprofile"
	dsn "github.com/aasanchez/ocpp16messages/diagnosticsstatusnotification"
	fn "github.com/aasanchez/ocpp16messages/firmwarestatusnotification"
	gllv "github.com/aasanchez/ocpp16messages/getlocallistversion"
	rn "github.com/aasanchez/ocpp16messages/reservenow"
	tm "github.com/aasanchez/ocpp16messages/triggermessage"
	uf "github.com/aasanchez/ocpp16messages/updatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

func TestRace_CancelReservationReq(t *testing.T) {
	t.Parallel()

	input := cc.ReqInput{ReservationId: 1}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := cc.Req(input)
		if err != nil {
			return fmt.Errorf("cancelreservation.Req: %w", err)
		}
		return nil
	})
}

func TestRace_CancelReservationConf(t *testing.T) {
	t.Parallel()

	input := cc.ConfInput{Status: "Accepted"}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := cc.Conf(input)
		if err != nil {
			return fmt.Errorf("cancelreservation.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_GetLocalListVersionReq(t *testing.T) {
	t.Parallel()

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := gllv.Req(gllv.ReqInput{})
		if err != nil {
			return fmt.Errorf("getlocallistversion.Req: %w", err)
		}
		return nil
	})
}

func TestRace_GetLocalListVersionConf(t *testing.T) {
	t.Parallel()

	input := gllv.ConfInput{ListVersion: 0}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := gllv.Conf(input)
		if err != nil {
			return fmt.Errorf("getlocallistversion.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_DiagnosticsStatusNotificationReq(t *testing.T) {
	t.Parallel()

	input := dsn.ReqInput{Status: "Uploaded"}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := dsn.Req(input)
		if err != nil {
			return fmt.Errorf("diagnosticsstatusnotification.Req: %w", err)
		}
		return nil
	})
}

func TestRace_DiagnosticsStatusNotificationConf(t *testing.T) {
	t.Parallel()

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := dsn.Conf(dsn.ConfInput{})
		if err != nil {
			return fmt.Errorf("diagnosticsstatusnotification.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_FirmwareStatusNotificationReq(t *testing.T) {
	t.Parallel()

	input := fn.ReqInput{Status: "Downloaded"}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := fn.Req(input)
		if err != nil {
			return fmt.Errorf("firmwarestatusnotification.Req: %w", err)
		}
		return nil
	})
}

func TestRace_FirmwareStatusNotificationConf(t *testing.T) {
	t.Parallel()

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := fn.Conf(fn.ConfInput{})
		if err != nil {
			return fmt.Errorf("firmwarestatusnotification.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_UpdateFirmwareConf(t *testing.T) {
	t.Parallel()

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := uf.Conf(uf.ConfInput{})
		if err != nil {
			return fmt.Errorf("updatefirmware.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_ClearChargingProfileConf(t *testing.T) {
	t.Parallel()

	input := cpt.ConfInput{Status: types.ClearChargingProfileStatusAccepted.String()}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := cpt.Conf(input)
		if err != nil {
			return fmt.Errorf("clearchargingprofile.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_TriggerMessageConf(t *testing.T) {
	t.Parallel()

	input := tm.ConfInput{Status: "Accepted"}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := tm.Conf(input)
		if err != nil {
			return fmt.Errorf("triggermessage.Conf: %w", err)
		}
		return nil
	})
}

func TestRace_ReserveNowConf(t *testing.T) {
	t.Parallel()

	input := rn.ConfInput{Status: "Accepted"}

	runConcurrent(t, raceWorkers, raceIterations, func(_, _ int) error {
		_, err := rn.Conf(input)
		if err != nil {
			return fmt.Errorf("reservenow.Conf: %w", err)
		}
		return nil
	})
}
