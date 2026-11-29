//go:build fuzz

package fuzz

import (
	"errors"
	"math"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	scp "github.com/aasanchez/ocpp16messages/setchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

func FuzzSetChargingProfileReq(f *testing.F) {
	f.Add(0, 1, 0, types.ChargingProfilePurposeTypeChargePointMaxProfile.String(), "Absolute")
	f.Add(1, 1, 0, types.ChargingProfilePurposeTypeTxProfile.String(), "Relative")
	f.Add(-1, 1, 0, types.ChargingProfilePurposeTypeChargePointMaxProfile.String(), "Absolute")
	f.Add(1, -1, 0, types.ChargingProfilePurposeTypeChargePointMaxProfile.String(), "Absolute")
	f.Add(1, 1, 0, "invalid-purpose", "Absolute")
	f.Add(1, 1, 0, types.ChargingProfilePurposeTypeChargePointMaxProfile.String(), "invalid-kind")

	f.Fuzz(func(
		t *testing.T,
		connectorId int,
		chargingProfileId int,
		stackLevel int,
		purpose string,
		kind string,
	) {
		if len(purpose) > maxFuzzLen || len(kind) > maxFuzzLen {
			t.Skip()
		}

		profile, buildErr := testutil.BuildChargingProfile(testutil.ChargingProfileInput{
			ChargingProfileId:      chargingProfileId,
			TransactionId:          nil,
			StackLevel:             stackLevel,
			ChargingProfilePurpose: purpose,
			ChargingProfileKind:    kind,
			RecurrencyKind:         nil,
			ValidFrom:              nil,
			ValidTo:                nil,
			ChargingSchedule: testutil.ChargingScheduleInput{
				ChargingRateUnit: types.ChargingRateUnitTypeW.String(),
				ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
					{
						StartPeriod:  0,
						Limit:        0,
						NumberPhases: nil,
					},
				},
			},
		})
		if buildErr != nil {
			// ocpp16types owns the ChargingProfile rules.
			return
		}

		req, err := scp.Req(scp.ReqInput{
			ConnectorId:        connectorId,
			CsChargingProfiles: profile,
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

		if connectorId < math.MinInt32 || connectorId > math.MaxInt32 {
			t.Fatalf("Req succeeded with connectorId=%d", connectorId)
		}

		if got := req.ConnectorId.Value(); got != int32(connectorId) {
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
