//go:build !functional && !integration

package clearchargingprofile_test

import (
	"errors"
	"fmt"
	"testing"

	ccp "github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_ClearChargingProfileReq(t *testing.T) {
	t.Parallel()

	purpose := types.ChargingProfilePurposeTypeTxProfile
	fields := ccp.ReqFields{
		Id:                     nil,
		ConnectorId:            nil,
		ChargingProfilePurpose: &purpose,
		StackLevel:             nil,
	}

	req, err := ccp.NewReq(fields)
	if err != nil {
		t.Fatalf("clearchargingprofile.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			*fields.ChargingProfilePurpose = types.
				ChargingProfilePurposeTypeTxDefaultProfile

			return nil
		}

		got := *req.ChargingProfilePurpose()
		if got != types.ChargingProfilePurposeTypeTxProfile {
			return fmt.Errorf(
				"%w: ChargingProfilePurpose() = %q",
				errChanged, got,
			)
		}

		return nil
	})
}

// TestRace_ClearChargingProfileConf builds ClearChargingProfile.conf from many
// goroutines at once.
func TestRace_ClearChargingProfileConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := ccp.NewConf(ccp.ConfFields{
			Status: types.ClearChargingProfileStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("clearchargingprofile.NewConf: %w", err)
		}

		return nil
	})
}
