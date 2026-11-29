//go:build fuzz

package fuzz

import (
	"errors"
	"math"
	"testing"

	scp "github.com/aasanchez/ocpp16messages/v2/setchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

func FuzzSetChargingProfileReq(f *testing.F) {
	f.Add(0, 1, 0, types.ChargingProfilePurposeChargePointMaxProfile.String(), "Absolute")
	f.Add(1, 1, 0, types.ChargingProfilePurposeTxProfile.String(), "Relative")
	f.Add(-1, 1, 0, types.ChargingProfilePurposeChargePointMaxProfile.String(), "Absolute")
	f.Add(1, -1, 0, types.ChargingProfilePurposeChargePointMaxProfile.String(), "Absolute")
	f.Add(1, 1, 0, "invalid-purpose", "Absolute")
	f.Add(1, 1, 0, types.ChargingProfilePurposeChargePointMaxProfile.String(), "invalid-kind")

	f.Fuzz(func(
		t *testing.T,
		connectorId int,
		chargingProfileId int,
		stackLevel int,
		purpose string,
		kind string,
	) {
		if len(purpose) > maxFuzzStringLen || len(kind) > maxFuzzStringLen {
			t.Skip()
		}

		req, err := scp.Req(scp.ReqInput{
			ConnectorId: connectorId,
			CsChargingProfiles: types.ChargingProfileInput{
				ChargingProfileID:      chargingProfileId,
				TransactionID:          nil,
				StackLevel:             stackLevel,
				ChargingProfilePurpose: purpose,
				ChargingProfileKind:    kind,
				RecurrencyKind:         nil,
				ValidFrom:              nil,
				ValidTo:                nil,
				ChargingSchedule: types.ChargingScheduleInput{
					ChargingRateUnit: types.ChargingRateUnitWatts.String(),
					ChargingSchedulePeriod: []types.ChargingSchedulePeriodInput{
						{
							StartPeriod:  0,
							Limit:        0,
							NumberPhases: nil,
						},
					},
				},
			},
		})
		if err != nil {
			if !errors.Is(err, types.ErrInvalidValue) && !errors.Is(err, types.ErrEmptyValue) {
				t.Fatalf(
					"error = %v, want wrapping ErrEmptyValue or ErrInvalidValue",
					err,
				)
			}

			return
		}

		if connectorId < 0 || connectorId > math.MaxInt32 {
			t.Fatalf("Req succeeded with connectorId=%d", connectorId)
		}

		if got := req.ConnectorId.Value(); got != uint32(connectorId) {
			t.Fatalf("ConnectorId = %d, want %d", got, connectorId)
		}

		if !req.CsChargingProfiles.ChargingProfilePurpose().IsValid() {
			t.Fatalf(
				"ChargingProfilePurpose() = %q, want valid",
				req.CsChargingProfiles.ChargingProfilePurpose().String(),
			)
		}
	})
}
