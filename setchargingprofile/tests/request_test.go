package setchargingprofile_test

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/setchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

const (
	overallLimit  = 0
	testProfileId = 100
	testLimit     = 32.0
)

func profile() types.ChargingProfile {
	return testutil.ChargingProfile(testutil.ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             0,
		ChargingProfilePurpose: "ChargePointMaxProfile",
		ChargingProfileKind:    "Absolute",
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: testutil.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "W",
			ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: testLimit, NumberPhases: nil},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	})
}

// connectorId 0 sets an overall limit for the Charge Point (section 6.43).
func TestNewReq(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.NewReq(setchargingprofile.ReqFields{
		ConnectorId:        testutil.Integer(overallLimit),
		CsChargingProfiles: profile(),
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := req.ConnectorId().Value(); got != overallLimit {
		t.Errorf(testutil.ErrorMismatchValue, overallLimit, got)
	}

	id := req.CsChargingProfiles().ChargingProfileId().Value()
	if id != testProfileId {
		t.Errorf(testutil.ErrorMismatchValue, testProfileId, id)
	}
}

func TestNewReq_ZeroChargingProfile(t *testing.T) {
	t.Parallel()

	_, err := setchargingprofile.NewReq(setchargingprofile.ReqFields{
		ConnectorId:        testutil.Integer(overallLimit),
		CsChargingProfiles: types.ChargingProfile{},
	})

	testutil.AssertFields(
		t, err, types.ErrEmptyValue,
		"csChargingProfiles.chargingProfilePurpose",
		"csChargingProfiles.chargingProfileKind",
		"csChargingProfiles.chargingSchedule.chargingRateUnit",
		"csChargingProfiles.chargingSchedule.chargingSchedulePeriod",
	)
}
