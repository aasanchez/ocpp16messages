//go:build !functional && !integration

package setchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

const (
	overallLimit    = 0
	testProfileId   = 100
	testLimit       = 32.0
	testStackLevel  = 0
	testStartPeriod = 0
	absolute        = "Absolute"
)

func profile() types.ChargingProfile {
	return testutil.ChargingProfile(testutil.ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: "ChargePointMaxProfile",
		ChargingProfileKind:    absolute,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: testutil.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "W",
			ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
				{
					StartPeriod:  testStartPeriod,
					Limit:        testLimit,
					NumberPhases: nil,
				},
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
